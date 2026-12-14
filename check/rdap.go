package check

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
)

// RDAP provides the registration data of the network the IP address belongs
// to: its name, prefix and abuse contact. The data is taken from the regional
// internet registry via https://rdap.org.
type RDAP struct {
	found    bool
	name     string
	prefixes []netip.Prefix
	abuse    string
}

type rdapNetwork struct {
	Name       string `json:"name"`
	CIDR0CIDRs []struct {
		V4Prefix string `json:"v4prefix"`
		V6Prefix string `json:"v6prefix"`
		// Length is a number, but LACNIC sends it as a string.
		Length jsontext.Value `json:"length"`
	} `json:"cidr0_cidrs"`
	Entities []rdapEntity `json:"entities"`
}

type rdapEntity struct {
	Roles    []string       `json:"roles"`
	VCard    jsontext.Value `json:"vcardArray"`
	Entities []rdapEntity   `json:"entities"`
}

func (r *RDAP) Check(addr netip.Addr) error {
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return nil
	}

	url := "https://rdap.org/ip/" + addr.String()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("rdap: %w", err)
	}
	req.Header.Set("Accept", "application/rdap+json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("rdap: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil // Not registered, e.g. a private address.
	default:
		return fmt.Errorf("rdap: getting %s: %s", url, resp.Status)
	}

	var network rdapNetwork
	if err := json.UnmarshalRead(resp.Body, &network); err != nil {
		return fmt.Errorf("rdap: decoding %s: %w", url, err)
	}

	r.found = true
	r.name = network.Name
	for _, c := range network.CIDR0CIDRs {
		a, err := netip.ParseAddr(c.V4Prefix + c.V6Prefix)
		if err != nil {
			continue
		}
		bits, err := strconv.Atoi(strings.Trim(string(c.Length), `"`))
		if err != nil {
			continue
		}
		r.prefixes = append(r.prefixes, netip.PrefixFrom(a, bits))
	}
	r.abuse = abuseEmail(network.Entities)

	return nil
}

// abuseEmail returns the email of the first entity with the abuse role.
// Registries such as ARIN nest the abuse entity inside another entity.
func abuseEmail(entities []rdapEntity) string {
	for _, e := range entities {
		if slices.Contains(e.Roles, "abuse") {
			if email := vcardEmail(e.VCard); email != "" {
				return email
			}
		}
		if email := abuseEmail(e.Entities); email != "" {
			return email
		}
	}
	return ""
}

// vcardEmail returns the first email from a jCard (RFC 7095) which looks
// like ["vcard", [["email", {}, "text", "abuse@example.com"], ...]].
func vcardEmail(vcard jsontext.Value) string {
	var card []any
	if err := json.Unmarshal(vcard, &card); err != nil || len(card) < 2 {
		return ""
	}
	props, _ := card[1].([]any)
	for _, p := range props {
		prop, _ := p.([]any)
		if len(prop) < 4 || prop[0] != "email" {
			continue
		}
		if email, ok := prop[3].(string); ok {
			return email
		}
	}
	return ""
}

func (r RDAP) String() string {
	if !r.found {
		return ""
	}
	parts := []string{r.name}
	for _, p := range r.prefixes {
		parts = append(parts, p.String())
	}
	return facts(
		"network", strings.Join(parts, " "),
		"abuse", r.abuse,
	)
}
