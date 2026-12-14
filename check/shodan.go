package check

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

// Shodan provides open ports, tags and known vulnerabilities of the IP
// address. The data is taken from https://internetdb.shodan.io.
type Shodan struct {
	found bool
	ports []int
	tags  []string
	vulns []string
}

func (s *Shodan) Check(addr netip.Addr) error {
	// InternetDB returns data for private addresses too; it's about some
	// other network's host so don't ask.
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return nil
	}

	url := "https://internetdb.shodan.io/" + addr.String()
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("shodan: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil // No data about this address.
	default:
		return fmt.Errorf("shodan: getting %s: %s", url, resp.Status)
	}

	var data struct {
		Ports []int    `json:"ports"`
		Tags  []string `json:"tags"`
		Vulns []string `json:"vulns"`
	}
	if err := json.UnmarshalRead(resp.Body, &data); err != nil {
		return fmt.Errorf("shodan: decoding %s: %w", url, err)
	}

	s.found = true
	s.ports = data.Ports
	s.tags = data.Tags
	s.vulns = data.Vulns
	return nil
}

func (s Shodan) String() string {
	if !s.found {
		return "shodan\t-"
	}
	ports := make([]string, len(s.ports))
	for i, p := range s.ports {
		ports[i] = strconv.Itoa(p)
	}
	parts := []string{"ports: " + strings.Join(ports, ",")}
	if len(s.tags) > 0 {
		parts = append(parts, "tags: "+strings.Join(s.tags, ","))
	}
	if len(s.vulns) > 0 {
		parts = append(parts, "vulns: "+strings.Join(s.vulns, ","))
	}
	return "shodan\t" + strings.Join(parts, ", ")
}
