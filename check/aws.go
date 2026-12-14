package check

import (
	"encoding/json/v2"
	"fmt"
	"net/netip"
	"os"
	"slices"
	"strings"
	"time"
)

// AWS tells whether the IP address belongs to Amazon Web Services and if so
// in which prefix, region and services. The data is taken from
// https://ip-ranges.amazonaws.com/ip-ranges.json.
type AWS struct {
	isOn     bool
	prefix   netip.Prefix
	region   string
	services []string
}

type awsIPRanges struct {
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

func (a *AWS) Check(addr netip.Addr) error {
	url := "https://ip-ranges.amazonaws.com/ip-ranges.json"
	// AWS updates the ranges several times a week so include the day in
	// the cached file name to refresh the data daily.
	filename, err := download(url, fmt.Sprintf(
		"aws-ip-ranges-%s.json",
		time.Now().Format("2006-01-02"),
	))
	if err != nil {
		return fmt.Errorf("aws: downloading %s: %w", url, err)
	}

	f, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("aws: %w", err)
	}
	defer f.Close()

	var ranges awsIPRanges
	if err := json.UnmarshalRead(f, &ranges); err != nil {
		return fmt.Errorf("aws: decoding %s: %w", filename, err)
	}

	match := func(prefix netip.Prefix, region, service string) {
		if !prefix.Contains(addr) {
			return
		}
		// A service can be listed for an IP address in several
		// overlapping prefixes. Report the most specific one.
		if !a.isOn || prefix.Bits() > a.prefix.Bits() {
			a.prefix = prefix
			a.region = region
		}
		a.isOn = true
		if !slices.Contains(a.services, service) {
			a.services = append(a.services, service)
		}
	}
	for _, p := range ranges.Prefixes {
		match(p.Prefix, p.Region, p.Service)
	}
	for _, p := range ranges.IPv6Prefixes {
		match(p.Prefix, p.Region, p.Service)
	}

	return nil
}

func (a AWS) String() string {
	if !a.isOn {
		return "aws: false"
	}
	return fmt.Sprintf("aws: true, prefix: %s, region: %s, services: %s",
		a.prefix, a.region, strings.Join(a.services, ","))
}
