package check

import (
	"fmt"
	"log"
	"net/netip"
)

// Checker gets information about an IP address and can be printed.
type Checker interface {
	Check(addr netip.Addr) error
	fmt.Stringer
}

// Do gets and prints information about an IP address by using the checkers.
func Do(addr netip.Addr, checkers ...Checker) {
	for _, checker := range checkers {
		if err := checker.Check(addr); err != nil {
			log.Print(err)
			continue
		}
		fmt.Println(checker)
	}
}
