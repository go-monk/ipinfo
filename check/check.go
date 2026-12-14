package check

import (
	"fmt"
	"log"
	"net/netip"
	"os"
	"regexp"
	"strings"
	"text/tabwriter"
)

// Checker gets information about an IP address and can be printed. String
// returns zero or more lines of tab-separated key and value; an empty string
// means nothing was found.
type Checker interface {
	Check(addr netip.Addr) error
	fmt.Stringer
}

// Do gets and prints information about an IP address by using the checkers.
// Errors are printed after the information. Values are colored only when
// printing to a terminal.
func Do(addr netip.Addr, checkers ...Checker) {
	color := useColor()
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	var errs []error
	for _, checker := range checkers {
		if err := checker.Check(addr); err != nil {
			errs = append(errs, err)
			continue
		}
		if s := checker.String(); s != "" {
			if !color {
				s = ansiRE.ReplaceAllString(s, "")
			}
			fmt.Fprintln(tw, s)
		}
	}
	tw.Flush()
	for _, err := range errs {
		log.Print(err)
	}
}

// facts formats key-value pairs as lines for String, skipping pairs with an
// empty value.
func facts(kv ...string) string {
	var lines []string
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] != "" {
			lines = append(lines, kv[i]+"\t"+kv[i+1])
		}
	}
	return strings.Join(lines, "\n")
}

// Colors for values that are a verdict. Only values are colored (they're the
// last column) so the escape codes don't upset the tabwriter alignment.
const (
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	red    = "\x1b[31m"
	reset  = "\x1b[0m"
)

func good(s string) string { return green + s + reset }
func warn(s string) string { return yellow + s + reset }
func bad(s string) string  { return red + s + reset }

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// useColor reports whether stdout is a terminal that wants color. See
// https://no-color.org.
func useColor() bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
