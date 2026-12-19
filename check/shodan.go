package check

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"gomonk.dev/ipinfo/color"
)

// Shodan provides open ports, tags, cpes and known vulnerabilities.
type Shodan struct {
	found bool
	cpes  []string
	ports []int
	tags  []string
	vulns []string
}

func (s *Shodan) Check(addr netip.Addr) error {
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
		CPEs  []string `json:"cpes"`
		Tags  []string `json:"tags"`
		Vulns []string `json:"vulns"`
	}
	if err := json.UnmarshalRead(resp.Body, &data); err != nil {
		return fmt.Errorf("shodan: decoding %s: %w", url, err)
	}

	s.found = true
	s.cpes = data.CPEs
	s.ports = data.Ports
	s.tags = data.Tags
	s.vulns = data.Vulns
	return nil
}

func (s Shodan) String() string {
	if !s.found {
		return ""
	}
	ports := make([]string, len(s.ports))
	for i, p := range s.ports {
		ports[i] = strconv.Itoa(p)
	}
	var vulns string
	if len(s.vulns) > 0 {
		vulns = color.Red(strings.Join(s.vulns, ","))
	}
	return fmt.Sprintf("shodan\t%s %s %s %s",
		strings.Join(ports, ","),
		strings.Join(s.cpes, ","),
		strings.Join(s.tags, ","),
		vulns,
	)
}
