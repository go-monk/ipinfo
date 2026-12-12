package check

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/oschwald/geoip2-golang/v2"
)

// Geo represents the geographical location of an IP address.
type Geo struct {
	city    string
	country string
}

// donwload downloads a gz file from the URL and returns the path to the
// downloaded and gunzipped file. If the file already exists its path is
// returned and no download nor gunzipping happens.
func download(URL string) (string, error) {
	parsedURL, err := url.Parse(URL)
	if err != nil {
		return "", err
	}
	baseFile := strings.TrimSuffix(path.Base(parsedURL.Path), ".gz")
	dstPath := filepath.Join(os.TempDir(), baseFile)

	if _, err := os.Stat(dstPath); err == nil {
		return dstPath, nil // File already exists, skipping download.
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err // Handle unexpected errors (e.g., permission issues).
	}

	resp, err := http.Get(URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("can't download %v: %v", URL, resp.Status)
	}

	gzReader, err := gzip.NewReader(resp.Body)
	if err != nil {
		return "", err
	}
	defer gzReader.Close()

	out, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err = io.Copy(out, gzReader); err != nil {
		return "", err
	}

	return dstPath, nil
}

func (g *Geo) Check(addr net.IP) error {
	url := fmt.Sprintf(
		"https://download.db-ip.com/free/dbip-city-lite-%s.mmdb.gz",
		time.Now().Format("2006-01"),
	)
	filename, err := download(url)
	if err != nil {
		return fmt.Errorf("geo: downloading %s: %w", url, err)
	}

	db, err := geoip2.Open(filename)
	if err != nil {
		return fmt.Errorf("geo: opening %s: %w", filename, err)
	}
	defer db.Close()

	ip, err := netip.ParseAddr(addr.String())
	if err != nil {
		return fmt.Errorf("geo: parsing address: %w", err)
	}

	geo, err := db.City(ip)
	if err != nil {
		return err
	}

	g.city = geo.City.Names.English
	g.country = geo.Country.Names.English

	return nil
}

func (g Geo) String() string {
	return fmt.Sprintf("geo: %s, %s", g.city, g.country)
}
