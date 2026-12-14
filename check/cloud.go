package check

import (
	"encoding/csv"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"log"
	"net/netip"
	"os"
	"slices"
	"strings"
	"time"
)

// Cloud tells whether the IP address belongs to a cloud or CDN provider and if
// so in which prefix, region and services. The data is taken from the
// providers' published IP ranges.
type Cloud struct {
	provider string
	prefix   netip.Prefix
	region   string
	services []string
}

var cloudProviders = []struct {
	name  string
	url   string
	parse func(io.Reader) ([]Cloud, error)
}{
	{"aws", "https://ip-ranges.amazonaws.com/ip-ranges.json", parseAWS},
	{"gcp", "https://www.gstatic.com/ipranges/cloud.json", parseGCP},
	{"cloudflare", "https://api.cloudflare.com/client/v4/ips", parseCloudflare},
	{"oracle", "https://docs.oracle.com/en-us/iaas/tools/public_ip_ranges.json", parseOracle},
	{"digitalocean", "https://digitalocean.com/geo/google.csv", parseDigitalOcean},
	{"github", "https://api.github.com/meta", parseGitHub},
	{"fastly", "https://api.fastly.com/public-ip-list", parseFastly},
}

func (c *Cloud) Check(addr netip.Addr) error {
	var failed int
	for _, p := range cloudProviders {
		ranges, err := loadCloudRanges(p.name, p.url, p.parse)
		if err != nil {
			// Don't let one provider spoil the others.
			log.Printf("cloud: %s: %v", p.name, err)
			failed++
			continue
		}
		for _, r := range ranges {
			r.provider = p.name
			c.match(addr, r)
		}
	}
	if failed == len(cloudProviders) {
		return fmt.Errorf("cloud: no provider data available")
	}
	return nil
}

// loadCloudRanges downloads (or reuses the cached copy of) a provider's IP
// ranges and parses them.
func loadCloudRanges(name, url string, parse func(io.Reader) ([]Cloud, error)) ([]Cloud, error) {
	// Providers update their ranges often so include the day in the
	// cached file name to refresh the data daily.
	filename, err := download(url, fmt.Sprintf(
		"cloud-%s-%s",
		name,
		time.Now().Format("2006-01-02"),
	))
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", url, err)
	}
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ranges, err := parse(f)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filename, err)
	}
	return ranges, nil
}

// match records r if its prefix contains addr. An address can be listed in several
// overlapping prefixes; the most specific one wins and services are collected
// from all matching prefixes of the winning provider.
func (c *Cloud) match(addr netip.Addr, r Cloud) {
	if !r.prefix.Contains(addr) {
		return
	}
	switch {
	case c.provider == "":
		c.provider, c.prefix, c.region = r.provider, r.prefix, r.region
	case c.provider != r.provider:
		if r.prefix.Bits() <= c.prefix.Bits() {
			return
		}
		c.provider, c.prefix, c.region = r.provider, r.prefix, r.region
		c.services = nil
	case r.prefix.Bits() > c.prefix.Bits():
		c.prefix, c.region = r.prefix, r.region
	}
	for _, s := range r.services {
		if s != "" && !slices.Contains(c.services, s) {
			c.services = append(c.services, s)
		}
	}
}

func (c Cloud) String() string {
	if c.provider == "" {
		return "cloud: false"
	}
	parts := []string{c.provider, "prefix: " + c.prefix.String()}
	if c.region != "" {
		parts = append(parts, "region: "+c.region)
	}
	if len(c.services) > 0 {
		parts = append(parts, "services: "+strings.Join(c.services, ","))
	}
	return "cloud: " + strings.Join(parts, ", ")
}

func parseAWS(r io.Reader) ([]Cloud, error) {
	var data struct {
		Prefixes []struct {
			Prefix  netip.Prefix `json:"ip_prefix"`
			Region  string       `json:"region"`
			Service string       `json:"service"`
		} `json:"prefixes"`
		IPv6Prefixes []struct {
			Prefix  netip.Prefix `json:"ipv6_prefix"`
			Region  string       `json:"region"`
			Service string       `json:"service"`
		} `json:"ipv6_prefixes"`
	}
	if err := json.UnmarshalRead(r, &data); err != nil {
		return nil, err
	}
	var ranges []Cloud
	for _, p := range data.Prefixes {
		ranges = append(ranges, Cloud{prefix: p.Prefix, region: p.Region, services: []string{p.Service}})
	}
	for _, p := range data.IPv6Prefixes {
		ranges = append(ranges, Cloud{prefix: p.Prefix, region: p.Region, services: []string{p.Service}})
	}
	return ranges, nil
}

func parseGCP(r io.Reader) ([]Cloud, error) {
	var data struct {
		Prefixes []struct {
			IPv4    netip.Prefix `json:"ipv4Prefix"`
			IPv6    netip.Prefix `json:"ipv6Prefix"`
			Service string       `json:"service"`
			Scope   string       `json:"scope"`
		} `json:"prefixes"`
	}
	if err := json.UnmarshalRead(r, &data); err != nil {
		return nil, err
	}
	var ranges []Cloud
	for _, p := range data.Prefixes {
		prefix := p.IPv4
		if !prefix.IsValid() {
			prefix = p.IPv6
		}
		ranges = append(ranges, Cloud{prefix: prefix, region: p.Scope, services: []string{p.Service}})
	}
	return ranges, nil
}

func parseCloudflare(r io.Reader) ([]Cloud, error) {
	var data struct {
		Result struct {
			IPv4 []netip.Prefix `json:"ipv4_cidrs"`
			IPv6 []netip.Prefix `json:"ipv6_cidrs"`
		} `json:"result"`
	}
	if err := json.UnmarshalRead(r, &data); err != nil {
		return nil, err
	}
	return prefixesToRanges(slices.Concat(data.Result.IPv4, data.Result.IPv6)), nil
}

func parseOracle(r io.Reader) ([]Cloud, error) {
	var data struct {
		Regions []struct {
			Region string `json:"region"`
			CIDRs  []struct {
				CIDR netip.Prefix `json:"cidr"`
				Tags []string     `json:"tags"`
			} `json:"cidrs"`
		} `json:"regions"`
	}
	if err := json.UnmarshalRead(r, &data); err != nil {
		return nil, err
	}
	var ranges []Cloud
	for _, reg := range data.Regions {
		for _, c := range reg.CIDRs {
			ranges = append(ranges, Cloud{prefix: c.CIDR, region: reg.Region, services: c.Tags})
		}
	}
	return ranges, nil
}

// parseDigitalOcean parses a geofeed (RFC 8805) CSV file with fields: prefix,
// country, region, city, postal code.
func parseDigitalOcean(r io.Reader) ([]Cloud, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.Comment = '#'
	var ranges []Cloud
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		prefix, err := netip.ParsePrefix(rec[0])
		if err != nil {
			continue
		}
		var region string
		if len(rec) >= 4 {
			region = strings.Trim(rec[3]+", "+rec[1], ", ")
		}
		ranges = append(ranges, Cloud{prefix: prefix, region: region})
	}
	return ranges, nil
}

// parseGitHub parses GitHub's meta API response whose keys are services
// (hooks, web, api, actions, ...) and values are lists of prefixes. Keys whose
// values are not lists of prefixes are skipped.
func parseGitHub(r io.Reader) ([]Cloud, error) {
	var data map[string]jsontext.Value
	if err := json.UnmarshalRead(r, &data); err != nil {
		return nil, err
	}
	var ranges []Cloud
	for service, raw := range data {
		var prefixes []netip.Prefix
		if err := json.Unmarshal(raw, &prefixes); err != nil {
			continue
		}
		for _, p := range prefixes {
			ranges = append(ranges, Cloud{prefix: p, services: []string{service}})
		}
	}
	// Map iteration is random; sort for a stable services order.
	slices.SortFunc(ranges, func(a, b Cloud) int {
		return strings.Compare(a.services[0], b.services[0])
	})
	return ranges, nil
}

func parseFastly(r io.Reader) ([]Cloud, error) {
	var data struct {
		IPv4 []netip.Prefix `json:"addresses"`
		IPv6 []netip.Prefix `json:"ipv6_addresses"`
	}
	if err := json.UnmarshalRead(r, &data); err != nil {
		return nil, err
	}
	return prefixesToRanges(slices.Concat(data.IPv4, data.IPv6)), nil
}

func prefixesToRanges(prefixes []netip.Prefix) []Cloud {
	ranges := make([]Cloud, len(prefixes))
	for i, p := range prefixes {
		ranges[i] = Cloud{prefix: p}
	}
	return ranges
}
