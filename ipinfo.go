package main

import (
	"log"
	"net"
	"os"

	"github.com/jreisinger/ipinfo/check"
)

func init() {
	log.SetPrefix("ipinfo: ")
	log.SetFlags(0)
}

func main() {

	if len(os.Args) != 2 {
		log.Fatal("supply an IP address")
	}
	addr := net.ParseIP(os.Args[1])
	if addr == nil {
		log.Fatalf("wrong IP address: %q", os.Args[1])
	}

	check.Do(addr,
		&check.ASN{},
		&check.DNS{},
		&check.Geo{},
	)
}
