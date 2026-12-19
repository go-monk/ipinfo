// Package check provides functions for getting and printing information about an IP address.
package check

import (
	"fmt"
	"log"
	"net/netip"
	"os"
	"text/tabwriter"
)

// Checker gets information about an IP address and can be printed.
type Checker interface {
	Check(addr netip.Addr) error
	fmt.Stringer
}

// Run gets and prints information about an IP address by using the checkers.
func Run(addr netip.Addr, checkers ...Checker) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	var errs []error
	for _, checker := range checkers {
		if err := checker.Check(addr); err != nil {
			errs = append(errs, err)
			continue
		}
		if s := checker.String(); s != "" {
			fmt.Fprintln(tw, s)
		}
	}
	tw.Flush()
	for _, err := range errs {
		log.Print(err)
	}
}
