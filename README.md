Ipinfo is a small CLI tool that provides information on an IP address:

```sh
$ go install gomonk.dev/ipinfo@latest

$ ipinfo 1.1.1.1
dns      one.one.one.one
geo      Sydney, Australia
asn      AS13335 CLOUDFLARENET - Cloudflare, Inc.
network  APNIC-LABS 1.1.1.0/24
abuse    helpdesk@apnic.net
route    1.1.1.0/24
rpki     valid
ports    53,80,443,2082,2087,2095
tags     pqc
```

Or run it without installing:

```sh
go run gomonk.dev/ipinfo@latest 1.1.1.1
```

Only what's found is shown: e.g. `cloud`, `tor` or `blocklist` lines appear
only when the IP address is in a cloud, is a Tor exit node or is blocklisted.
In a terminal, verdicts are colored green (good), yellow (warning) or red
(bad); set `NO_COLOR` to turn that off.

It's easy to extend, just implement the `Checker` interface. Its `String`
method returns tab-separated key and value lines, or an empty string when
nothing was found.
