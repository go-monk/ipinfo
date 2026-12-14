Ipinfo is a small CLI tool that provides information on an IP address:

```sh
$ go install gomonk.dev/ipinfo@latest

$ ipinfo 1.1.1.1
asn     CLOUDFLARENET - Cloudflare, Inc.
cloud   false
dns     one.one.one.one
geo     Sydney, Australia
tor     false
```

Or run it without installing:

```sh
go run gomonk.dev/ipinfo@latest 1.1.1.1
```

It's easy to extend, just implement the `Checker` interface.
