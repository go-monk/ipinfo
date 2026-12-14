package check

import (
	"bufio"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"time"
)

// ASN provides the autonomous system (AS) of the IP address. The data is
// taken from https://iptoasn.com.
type ASN struct {
	number      string
	countryCode string
	description string
}

func (a *ASN) Check(addr net.IP) error {
	url := "https://iptoasn.com/data/ip2asn-combined.tsv.gz"
	// The URL doesn't change so include the month in the
	// cached file name to refresh the data monthly.
	filename, err := downloadGz(url, fmt.Sprintf(
		"ip2asn-combined-%s.tsv",
		time.Now().Format("2006-01"),
	))
	if err != nil {
		return fmt.Errorf("asn: downloading %s: %w", url, err)
	}

	ip, err := netip.ParseAddr(addr.String())
	if err != nil {
		return fmt.Errorf("asn: parsing address: %w", err)
	}

	if err := a.search(ip, filename); err != nil {
		return fmt.Errorf("asn: searching %s in %s: %w", ip, filename, err)
	}

	return nil
}

// search finds the IP address in the TSV file and fills in the AS data. Each
// line of the file has fields: range_start, range_end, AS_number,
// country_code, AS_description.
func (a *ASN) search(ip netip.Addr, tsvFile string) error {
	f, err := os.Open(tsvFile)
	if err != nil {
		return err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	for s.Scan() {
		fields := strings.Split(s.Text(), "\t")
		if len(fields) < 5 {
			continue
		}
		first, err := netip.ParseAddr(fields[0])
		if err != nil {
			continue
		}
		last, err := netip.ParseAddr(fields[1])
		if err != nil {
			continue
		}
		if ip.Compare(first) >= 0 && ip.Compare(last) <= 0 {
			a.number = fields[2]
			a.countryCode = fields[3]
			a.description = fields[4]
			return nil
		}
	}
	if err := s.Err(); err != nil {
		return err
	}
	return fmt.Errorf("not found")
}

func (a ASN) String() string {
	return fmt.Sprintf("asn: %s", a.description)
}
