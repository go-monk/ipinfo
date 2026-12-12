Ipinfo is a small CLI tool that provides information on an IP address.

```
$ go install github.com/jreisinger/ipinfo@latest

$ ipinfo 1.1.1.1
asn: Cloudflare, Inc.
dns: one.one.one.one
geo: Sydney, Australia
```

It's easy to extend, just implement the `Checker` interface. 
