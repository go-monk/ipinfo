package check

import (
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/oschwald/geoip2-golang/v2"
)

// Geo represents the geographical location of an IP address.
type Geo struct {
	city    string
	country string
}

func (g *Geo) Check(addr net.IP) error {
	name := fmt.Sprintf("dbip-city-lite-%s.mmdb", time.Now().Format("2006-01"))
	url := "https://download.db-ip.com/free/" + name + ".gz"
	filename, err := downloadGz(url, name)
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
