package check

import (
	"fmt"
	"log"
	"net"
)

// Checker gets information about an IP address and can be printed.
type Checker interface {
	Check(addr net.IP) error
	fmt.Stringer
}

// Do gets and prints information about an IP address by using the checkers.
func Do(addr net.IP, checkers ...Checker) {
	for _, checker := range checkers {
		if err := checker.Check(addr); err != nil {
			log.Print(err)
			continue
		}
		fmt.Println(checker)
	}
}
