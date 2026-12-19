package main

import (
	"log"
	"net/netip"
	"os"

	"gomonk.dev/ipinfo/check"
)

func init() {
	log.SetPrefix("ipinfo: ")
	log.SetFlags(0)
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("supply an IP address")
	}

	addr, err := netip.ParseAddr(os.Args[1])
	if err != nil {
		log.Fatalf("wrong IP address: %q", os.Args[1])
	}
	addr = addr.Unmap() // treat ::ffff:1.2.3.4 as 1.2.3.4

	check.Run(addr,
		&check.DNS{},
		&check.Geo{},
		&check.ASN{},
		&check.FireHOL{},
		&check.Tor{},
		&check.Shodan{},
	)
}
