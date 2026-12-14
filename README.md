Ipinfo is a small CLI tool that provides information on an IP address.

```
$ go install gomonk.dev/ipinfo@latest

$ ipinfo 1.1.1.1
asn: Cloudflare, Inc.
dns: one.one.one.one
geo: Sydney, Australia
```

Or run it without installing:

```
$ go run gomonk.dev/ipinfo@latest 1.1.1.1
```

It's easy to extend, just implement the `Checker` interface. 
