package check

import (
	"bufio"
	"fmt"
	"net/netip"
	"os"
	"strings"
	"time"
)

// Tor tells whether the IP address is a Tor exit node. The data is taken from
// https://check.torproject.org/torbulkexitlist.
type Tor struct {
	isExit bool
}

func (t *Tor) Check(addr netip.Addr) error {
	url := "https://check.torproject.org/torbulkexitlist"
	// Exit nodes come and go so include the day in the cached file name
	// to refresh the data daily.
	filename, err := download(url, fmt.Sprintf(
		"tor-exit-nodes-%s.txt",
		time.Now().Format("2006-01-02"),
	))
	if err != nil {
		return fmt.Errorf("tor: downloading %s: %w", url, err)
	}

	f, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("tor: %w", err)
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	for s.Scan() {
		exit, err := netip.ParseAddr(strings.TrimSpace(s.Text()))
		if err != nil {
			continue
		}
		if exit == addr {
			t.isExit = true
			return nil
		}
	}
	if err := s.Err(); err != nil {
		return fmt.Errorf("tor: reading %s: %w", filename, err)
	}
	return nil
}

func (t Tor) String() string {
	if !t.isExit {
		return ""
	}
	return facts("tor", warn("exit node"))
}
