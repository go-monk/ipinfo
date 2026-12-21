Ipinfo is a small CLI tool that provides information on an IP address:

```sh
$ go install gomonk.dev/ipinfo@latest

$ ipinfo 1.1.1.1
dns     one.one.one.one
geo     Sydney, Australia
asn     AS13335 CLOUDFLARENET - Cloudflare, Inc.
shodan  53,80,443,2082,2087,8080 cpe:/a:cloudflare:cloudflare pqc
```

The information is gathered in a passive way, i.e. ipinfo does not connect to the IP address.

It's easy to extend, just implement the `Checker` interface.
