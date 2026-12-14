package check

import (
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/oschwald/geoip2-golang/v2"
)

// ASN identifies the organization that owns the IP address.
type ASN struct {
	org string
}

func (a *ASN) Check(addr net.IP) error {
	url := fmt.Sprintf(
		"https://download.db-ip.com/free/dbip-asn-lite-%s.mmdb.gz",
		time.Now().Format("2006-01"),
	)
	filename, err := downloadGz(url)
	if err != nil {
		return fmt.Errorf("asn: downloading %s: %w", url, err)
	}

	db, err := geoip2.Open(filename)
	if err != nil {
		return fmt.Errorf("asn: opening %s: %w", filename, err)
	}
	defer db.Close()

	ip, err := netip.ParseAddr(addr.String())
	if err != nil {
		return fmt.Errorf("asn: parsing address: %w", err)
	}

	g, err := db.ASN(ip)
	if err != nil {
		return fmt.Errorf("asn: %w", err)
	}

	a.org = g.AutonomousSystemOrganization

	return nil
}

func (a ASN) String() string {
	return fmt.Sprintf("asn: %s", a.org)
}
