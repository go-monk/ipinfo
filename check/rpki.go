package check

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// RPKI tells whether the route announcing the IP address is authorized by a
// ROA (Route Origin Authorization). Status is valid, invalid_asn,
// invalid_length or unknown (no ROA). An invalid route hints at a hijack or a
// misconfiguration. The data is taken from https://stat.ripe.net.
type RPKI struct {
	prefix  netip.Prefix
	origins []rpkiOrigin
}

type rpkiOrigin struct {
	asn    string
	status string
}

func (r *RPKI) Check(addr netip.Addr) error {
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return nil
	}

	// Find the announced prefix and its origin AS(es).
	var info struct {
		Data struct {
			ASNs   []string `json:"asns"`
			Prefix string   `json:"prefix"`
		} `json:"data"`
	}
	if err := ripestat("network-info", url.Values{
		"resource": {addr.String()},
	}, &info); err != nil {
		return fmt.Errorf("rpki: %w", err)
	}
	if info.Data.Prefix == "" {
		return nil // Not announced in BGP.
	}
	prefix, err := netip.ParsePrefix(info.Data.Prefix)
	if err != nil {
		return fmt.Errorf("rpki: %w", err)
	}
	r.prefix = prefix

	// Validate each origin; a prefix can be announced by several ASes.
	for _, asn := range info.Data.ASNs {
		var v struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
		}
		if err := ripestat("rpki-validation", url.Values{
			"resource": {asn},
			"prefix":   {prefix.String()},
		}, &v); err != nil {
			return fmt.Errorf("rpki: %w", err)
		}
		r.origins = append(r.origins, rpkiOrigin{asn, v.Data.Status})
	}

	return nil
}

// ripestat calls a RIPEstat data API and decodes the response into v.
func ripestat(call string, params url.Values, v any) error {
	u := "https://stat.ripe.net/data/" + call + "/data.json?" + params.Encode()
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("getting %s: %s", u, resp.Status)
	}
	if err := json.UnmarshalRead(resp.Body, v); err != nil {
		return fmt.Errorf("decoding %s: %w", u, err)
	}
	return nil
}

func (r RPKI) String() string {
	if len(r.origins) == 0 {
		return "rpki\t-"
	}
	parts := make([]string, len(r.origins))
	for i, o := range r.origins {
		parts[i] = fmt.Sprintf("%s, AS%s %s", o.status, o.asn, r.prefix)
	}
	return "rpki\t" + strings.Join(parts, "; ")
}
