// Package check provides functions for getting and printing information about an IP address.
package check

import (
	"fmt"
	"log"
	"net/netip"
	"os"
	"sync"
	"text/tabwriter"
)

// Checker gets information about an IP address and can be printed.
type Checker interface {
	Check(addr netip.Addr) error
	fmt.Stringer
}

// Run concurrently runs the checkers on an IP address and prints the results
// in the order the checkers were given, followed by any errors. Tabbed columns
// are properly aligned.
func Run(addr netip.Addr, checkers ...Checker) {
	errs := make([]error, len(checkers))
	var wg sync.WaitGroup
	for i, checker := range checkers {
		wg.Go(func() { errs[i] = checker.Check(addr) })
	}
	wg.Wait()

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for i, checker := range checkers {
		if errs[i] != nil {
			continue
		}
		if s := checker.String(); s != "" {
			fmt.Fprintln(tw, s)
		}
	}
	tw.Flush()

	for _, err := range errs {
		if err != nil {
			log.Print(err)
		}
	}
}
