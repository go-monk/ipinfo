Ipinfo is a small CLI tool that provides information on an IP address:

```sh
$ go install gomonk.dev/ipinfo@latest

$ ipinfo 171.25.193.79
dns     tor-exit-read-me.dfri.se
geo     Stockholm, Sweden
asn     AS198093 DFRI-AS Foreningen for digitala fri- och rattigheter
tor     exit node
shodan  443,444,9001,9101 cpe:/a:f5:nginx self-signed,pqc,tor
```

The information is gathered in a passive way, i.e. ipinfo does not connect to the IP address.

It's easy to extend, just implement the `Checker` interface.
