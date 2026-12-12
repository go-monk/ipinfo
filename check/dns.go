package check

import (
	"fmt"
	"net"
	"strings"
)

// DNS provides human readable names associated with the IP address.
type DNS struct {
	names []string
}

func (d *DNS) Check(addr net.IP) error {
	names, err := net.LookupAddr(addr.String())
	if err != nil {
		return fmt.Errorf("dns: %w", err)
	}
	for _, name := range names {
		d.names = append(d.names, strings.TrimSuffix(name, "."))
	}
	return nil
}

func (d DNS) String() string {
	return fmt.Sprintf("dns: %s", strings.Join(d.names, ","))
}
