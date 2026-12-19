package check

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
)

// DNS provides human readable names.
type DNS struct {
	names []string
}

func (d *DNS) Check(addr netip.Addr) error {
	names, err := net.LookupAddr(addr.String())
	if dnsErr, ok := errors.AsType[*net.DNSError](err); ok && dnsErr.IsNotFound {
		return nil // No reverse DNS record.
	}
	if err != nil {
		return fmt.Errorf("dns: %w", err)
	}
	for _, name := range names {
		d.names = append(d.names, strings.TrimSuffix(name, "."))
	}
	return nil
}

func (d DNS) String() string {
	if len(d.names) == 0 {
		return ""
	}
	return fmt.Sprintf("dns\t%s", strings.Join(d.names, ","))
}
