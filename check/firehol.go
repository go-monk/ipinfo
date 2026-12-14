package check

import (
	"bufio"
	"fmt"
	"net/netip"
	"os"
	"strings"
	"time"
)

// FireHOL tells whether the IP address is on the FireHOL level 1 blocklist
// and if so in which prefix. The list combines Spamhaus DROP and EDROP,
// DShield, Feodo and bogons. See https://iplists.firehol.org/?ipset=firehol_level1.
type FireHOL struct {
	listed bool
	prefix netip.Prefix
}

func (f *FireHOL) Check(addr netip.Addr) error {
	url := "https://raw.githubusercontent.com/firehol/blocklist-ipsets/master/firehol_level1.netset"
	// The list is updated continuously so include the day in the cached
	// file name to refresh the data daily.
	filename, err := download(url, fmt.Sprintf(
		"firehol-level1-%s.netset",
		time.Now().Format("2006-01-02"),
	))
	if err != nil {
		return fmt.Errorf("firehol: downloading %s: %w", url, err)
	}

	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("firehol: %w", err)
	}
	defer file.Close()

	s := bufio.NewScanner(file)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		prefix, err := parsePrefixOrAddr(line)
		if err != nil {
			continue
		}
		// Prefixes don't overlap within the list; the first match is it.
		if prefix.Contains(addr) {
			f.listed = true
			f.prefix = prefix
			return nil
		}
	}
	if err := s.Err(); err != nil {
		return fmt.Errorf("firehol: reading %s: %w", filename, err)
	}
	return nil
}

// parsePrefixOrAddr parses a CIDR prefix or a single IP address, which is
// treated as a prefix of full length.
func parsePrefixOrAddr(s string) (netip.Prefix, error) {
	if strings.Contains(s, "/") {
		return netip.ParsePrefix(s)
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, err
	}
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

func (f FireHOL) String() string {
	if !f.listed {
		return "firehol\tfalse"
	}
	return fmt.Sprintf("firehol\ttrue, prefix: %s", f.prefix)
}
