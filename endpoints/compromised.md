# `compromised` — compromised IP addresses and domains (free)

Two free threat-intelligence feeds behind one method:

- **Compromised IPs** (`dataset_type=ip`, `ip-all`): IP addresses caught attacking [NetAPI Nightwatch](https://netapi.com/compromised-ips/), NetAPI's own honeypot network (password guessing, exploits, malware downloads). Every address on the list attacked one of the sensors or hosts the malware used in those attacks. Rebuilt every hour. Available as a plain list, as CSV or JSON Lines with threat data, in firewall formats, and as filtered custom lists.
- **Compromised domains** (`dataset_type=url`, `url-all`): phishing domains confirmed by CERT Polska, malware domains that NetAPI finds delegated to the nameservers of sinkhole operators, and domains NetAPI finds on a nameserver pair or IP address where at least five domains, and at least half of all domains there, are confirmed phishing, or whose homepage redirects to confirmed phishing. Every domain carries its source, the domains of NetAPI's own detection also the evidence. Rebuilt daily. Available as a plain list, in hosts-file format, in Adblock, dnsmasq and Unbound format, as CSV or JSON Lines with threat data, and without the sinkholed domains.

- **Authentication:** none
- **Response:** plain text (`text/plain; charset=utf-8`, or CSV / JSON Lines), served as a file download
- **License:** [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), free for any use with attribution to NetAPI

## Request

```
GET https://netapi.com/api2/?method=compromised&dataset_type={ip|ip-all|url|url-all}
```

| `dataset_type` | Contents | Size (Nov 2026) |
|---|---|---|
| `ip` | IP addresses that attacked NetAPI Nightwatch in the last 48 hours, the **live** blocklist | ~29,000 |
| `ip-all` | IP addresses that attacked NetAPI Nightwatch in the last 30 days (every address ever listed until 2026-11-20) | ~131,000 |
| `url` | Domains in the **live** list: phishing (CERT Polska), sinkholed malware domains and domains related to phishing | ~284,000 |
| `url-all` | The historical list: every domain listed by CERT Polska and by NetAPI's own detection, and the domains of blackbook, a source until 2026-11-22 | ~630,000 |

Statistics, a map of attack origins, a list builder and the attack types of the IP feed are on [netapi.com/compromised-ips/](https://netapi.com/compromised-ips/). The domain feed is on [netapi.com/compromised-urls/](https://netapi.com/compromised-urls/).

## Compromised IPs

### Plain list

Without `format` (or with `format=plain`) the response is one IPv4 address per line after a `#` comment line. There is no CSV header.

`dataset_type=ip` (filename `compromised_ip.csv`):

```
# NetAPI.com - currently compromised IPs (2026-11-01). https://netapi.com/compromised-ips/
1.10.132.54
1.10.214.100
```

`dataset_type=ip-all` (filename `compromised_ip_30d.csv`) starts with `# NetAPI.com - compromised IP addresses (last 30 days). https://netapi.com/compromised-ips/`

### Output formats

| `format` | Contents | Filename |
|---|---|---|
| `plain` (default) | One IP address per line, as above | `compromised_ip.csv`, `compromised_ip_30d.csv` |
| `csv` | One row per address with threat data, header row first (fields below) | `compromised_ips_live.csv`, `compromised_ips_30d.csv` |
| `jsonl` | One JSON object per address (JSON Lines, fields below) | `compromised_ips_live.jsonl`, `compromised_ips_30d.jsonl` |
| `ipset` | `ipset save` layout for the set `netapi-compromised`. Load with `ipset restore -exist < file` | `compromised_ips_custom.ipset` |
| `nftables` | The set `compromised_ips` in the table `inet netapi`. Load with `nft -f file`, drop with a rule such as `ip saddr @compromised_ips drop` | `compromised_ips_custom.nft` |
| `iptables` | The chain `NETAPI-COMPROMISED` with one DROP rule per address. Load with `iptables-restore --noflush < file` and jump to the chain from INPUT | `compromised_ips_custom.rules` |
| `mikrotik` | A RouterOS script that adds the addresses to the address list `netapi-compromised` with a two-day timeout (dynamic entries kept in memory, they leave by themselves two days after the list last carried them). Run it with `/import` | `compromised_ips_custom.rsc` |
| `cidr` | The addresses collapsed into the fewest CIDR blocks, one per line | `compromised_ips_custom.txt` |

Any other `format` value is ignored and the plain list is returned, as before. `format=hosts` is for the domain lists only (405 on the IP lists).

`header=0` leaves out the first comment line of the plain list, so every line is an IP address. For tools that read each line as an entry:

```
https://netapi.com/api2/?method=compromised&dataset_type=ip&header=0
```

### Fixed file names

The same plain lists without the comment line, under a fixed file name. For firewalls and router scripts that name their
cache file after the last part of the URL (no query string). Only `token` and `source` are read, other parameters are
ignored.

| URL | Same as |
|---|---|
| `https://netapi.com/api2/netapi-compromised-ips.txt` | `dataset_type=ip&header=0` (live, 48 hours) |
| `https://netapi.com/api2/netapi-compromised-ips-30d.txt` | `dataset_type=ip-all&header=0` (last 30 days) |
| `https://netapi.com/api2/netapi-compromised-domains.txt` | `dataset_type=url&header=0` |
| `https://netapi.com/api2/netapi-compromised-domains-hosts.txt` | `dataset_type=url&format=hosts&header=0` |
| `https://netapi.com/api2/netapi-compromised-domains-short.txt` | `dataset_type=url&sinkholes=0&header=0` (without sinkholed domains) |
| `https://netapi.com/api2/netapi-compromised-domains-short-hosts.txt` | `dataset_type=url&sinkholes=0&format=hosts&header=0` |
| `https://netapi.com/api2/netapi-compromised-domains-adblock.txt` | `dataset_type=url&format=adblock` |
| `https://netapi.com/api2/netapi-compromised-domains-short-adblock.txt` | `dataset_type=url&sinkholes=0&format=adblock` |
| `https://netapi.com/api2/netapi-compromised-domains-dnsmasq.txt` | `dataset_type=url&format=dnsmasq` |
| `https://netapi.com/api2/netapi-compromised-domains-short-dnsmasq.txt` | `dataset_type=url&sinkholes=0&format=dnsmasq` |
| `https://netapi.com/api2/netapi-compromised-domains-unbound.txt` | `dataset_type=url&format=unbound` |
| `https://netapi.com/api2/netapi-compromised-domains-short-unbound.txt` | `dataset_type=url&sinkholes=0&format=unbound` |

The Adblock, dnsmasq and Unbound files keep their comment lines under the fixed names too: the blockers read them as comments.

### Suricata ruleset

`https://netapi.com/api2/netapi-suricata.tar.gz` (also `dataset_type=url&format=suricata`): the live domain list and the
live IP list as a Suricata 8 ruleset, rebuilt together with the lists.

- Domains: DNS query, HTTP host, TLS and QUIC server name. A listed registrable domain also matches its subdomains, a
  listed host (`login.example.com`) matches as it is. Malware domains held by sinkholes (`trojan-activity`) and phishing
  domains (`social-engineering`) have rules of their own.
- IPs: inbound traffic to `$HOME_NET` from an address of the live list, at most one alert per address an hour
  (`misc-attack`).
- Signature IDs 3520001-3529999. Needs Suricata 8.0 or newer (the `domain` and `to_lowercase` transforms).

```
suricata-update add-source netapi https://netapi.com/api2/netapi-suricata.tar.gz
suricata-update
```

An IP address listed by mistake can be checked and removed by its owner on [netapi.com/compromised-ips/removal/](https://netapi.com/compromised-ips/removal/)
(email confirmation, a new attack lists it again).

### Filters

The parameters of the [list builder](https://netapi.com/compromised-ips/#build). Combine them freely with any format.

| Parameter | Values |
|---|---|
| `window` | With `dataset_type=ip-all`: `24h`, `48h`, `7d` or `30d`, the addresses that attacked within that time. `dataset_type=ip` is the 48-hour list; `window=24h` narrows it to 24 hours |
| `category` | `A` malware (infection attempts and the servers they download from), `B` password guessing, `C` exploits, `D` form spam (messages posted through the contact or comment forms of sites that have no real visitors). Several separated by commas: `category=B,C` |
| `threat` | Attack types, for example `ssh-bruteforce,rdp-bruteforce`. An address matches when it did one of them within the window |
| `country` | Two-letter country codes of the addresses to keep, for example `country=cn,ru` |
| `country_not` | Two-letter country codes of the addresses to leave out. Use `country` or `country_not`, not both |
| `min_sensors` | Only addresses seen by at least this many sensors, `1` to `100` |

Common attack types: `ms17-010-exploit`, `ssh-bruteforce`, `telnet-bruteforce`, `mssql-bruteforce`, `rdp-bruteforce`, `wp-login-bruteforce`, `mirai-loader`, `malware-download`, `bot-dropper`, `shell-recon`, `ssh-key-implant-mdrfckr`, `env-file-hunting`, `git-exposure`. The full set (about 80 types) appears in the `threats` field of the CSV / JSON Lines lists.

Example, addresses that guessed passwords in the last 7 days and were seen by at least two sensors, as an nftables set:

```
https://netapi.com/api2/?method=compromised&dataset_type=ip-all&window=7d&category=B&min_sensors=2&format=nftables
```

A filtered list and the `nftables`, `iptables`, `mikrotik` and `cidr` formats start with a comment line such as:

```
# NetAPI.com - compromised IPs, custom list (2026-11-01 16:20 UTC), 1549 addresses. Source: https://netapi.com/compromised-ips/ (CC BY 4.0).
```

The `ipset` format has no comment line (`ipset restore` does not accept one).

Every link returns the list as of the last hourly rebuild, so a cron job or a firewall can poll it, for example once an hour.

### CSV and JSON Lines fields

| Field | Meaning |
|---|---|
| `ip` | IPv4 address |
| `first_seen`, `last_seen` | First and latest attack on our sensors, UTC, ISO 8601 |
| `category` | `A` malware (infection attempt or payload server), `B` password guessing, `C` exploit, `D` form spam (the most severe one seen) |
| `top_threat` | The most severe attack type of the address |
| `threats` | CSV: attack types joined with `\|`. JSON: objects with `type`, `name`, `family`, `cve`, `mitre` (MITRE ATT&CK technique IDs), `first`, `last`, `days` |
| `country`, `asn`, `as_name` | Country code and network of the address |
| `sensors` | Number of NetAPI Nightwatch sensors that saw it |

CSV:

```
ip,first_seen,last_seen,category,top_threat,threats,country,asn,as_name,sensors
1.10.132.54,2026-11-01T05:11:30Z,2026-11-01T05:14:18Z,C,ms17-010-exploit,ms17-010-exploit,TH,23969,"TOT-NET - TOT Public Company Limited",1
```

JSON Lines (one object per line, shown wrapped here):

```json
{"ip":"1.10.132.54","category":"C","top_threat":"ms17-010-exploit",
 "first_seen":"2026-11-01T05:11:30Z","last_seen":"2026-11-01T05:14:18Z",
 "country":"TH","asn":23969,"as_name":"TOT-NET - TOT Public Company Limited","sensors":1,
 "threats":[{"type":"ms17-010-exploit","name":"EternalBlue (MS17-010) exploit","family":"service-exploit",
   "cve":"CVE-2017-0144","mitre":["T1210","T1190"],"first":"2026-11-01T05:11:30Z","last":"2026-11-01T05:14:18Z","days":1}]}
```

## Compromised domains

`dataset_type=url` (filename `compromised_url.csv`):

```
# NetAPI.com - currently compromised URLs (2026-11-01). https://netapi.com/compromised-urls/
000359.xyz
00zyku.com
```

`dataset_type=url-all` (filename `compromised_url_history.csv`) starts with `# NetAPI.com - compromised URLs (historical). https://netapi.com/compromised-urls/`

`format=hosts` returns the domain lists in hosts-file format, one `0.0.0.0 domain` line per domain, for hosts-based blockers (dnsmasq `addn-hosts`, AdAway, Pi-hole). Filenames `compromised_domains_hosts.txt` and `compromised_domains_history_hosts.txt`:

```
https://netapi.com/api2/?method=compromised&dataset_type=url&format=hosts
```

`header=0` leaves out the first comment line here too, with or without `format=hosts`: `https://netapi.com/api2/?method=compromised&dataset_type=url&header=0`.

### DNS blocker formats

The live list (`dataset_type=url` only, also with `sinkholes=0`) as ready files for DNS blockers. Unlike the hosts format, a
rule in these three formats also blocks every subdomain of the listed domain. Each file opens with comment lines that the
blocker reads as comments, so `header=0` changes nothing.

| `format` | Line | For | Filename |
|---|---|---|---|
| `adblock` | `\|\|domain^` | AdGuard Home, AdGuard, uBlock Origin, Adblock Plus. The file opens with `! Title`, `! Expires: 1 day` and the date | `compromised_domains_adblock.txt` |
| `dnsmasq` | `address=/domain/#` | dnsmasq (also OpenWrt and other routers that run it): answers `0.0.0.0` and `::`. Load it with `conf-file=` or put it into `/etc/dnsmasq.d/` | `compromised_domains_dnsmasq.txt` |
| `unbound` | `local-zone: "domain." always_nxdomain` | Unbound (works from version 1.6): answers NXDOMAIN. The rules follow a `server:` line, so the file can be included inside or outside the `server:` clause (`include: /path/file`) | `compromised_domains_unbound.txt` |

With `sinkholes=0` the filenames are `compromised_domains_no_sinkholes_adblock.txt` and so on.

```
https://netapi.com/api2/?method=compromised&dataset_type=url&sinkholes=0&format=adblock
```

```
! Title: NetAPI.com - currently compromised domains without sinkholed domains
! Description: Adblock format, a rule also blocks the subdomains of the listed domain.
! Homepage: https://netapi.com/compromised-urls/
! License: CC BY 4.0, https://creativecommons.org/licenses/by/4.0/
! Expires: 1 day
! Last modified: 2026-12-08
||mosoli.com^
||newnotify.online^
```

### Domains with threat data

`format=csv` and `format=jsonl` return the live list (`dataset_type=url` only) with the source of every domain. Filenames `compromised_domains.csv` and `compromised_domains.jsonl`:

```
https://netapi.com/api2/?method=compromised&dataset_type=url&format=csv
```

```
domain,threat_type,evidence,first_seen,last_seen
000359.xyz,cert-polska,,2026-11-18,2026-11-21
time-popcorn.net,sinkhole-ns,ns sinkhole-00.shadowserver.org,2026-10-22,2026-11-22
```

| Field | Meaning |
|---|---|
| `domain` | The domain name |
| `threat_type` | The source the domain is listed under: `cert-polska` (phishing confirmed by CERT Polska), `sinkhole-ns` (a malware domain on the nameservers of a sinkhole operator, found by NetAPI) or `related-phishing` (a domain on a nameserver pair or IP address where at least five domains, and at least half of all domains there, are confirmed phishing, or whose homepage redirects to confirmed phishing, found by NetAPI) |
| `evidence` | What NetAPI's own detection kept with the entry: the sinkhole nameserver (`ns sc-a.sinkhole.shadowserver.org`), or the nameserver pair, address or redirect target shared with confirmed phishing. Empty in CSV and `null` in JSON for `cert-polska` |
| `first_seen` | The day the domain was first listed, UTC (`YYYY-MM-DD`) |
| `last_seen` | The last day its source confirmed it, UTC |

The CSV follows RFC 4180 (a quote inside a field is doubled). JSON Lines carries the same five fields, one object per line.

### Without sinkholed domains

`sinkholes=0` leaves out the sinkholed malware domains: domains that were taken over by a sinkhole and no longer serve anything harmful. A request to such a domain shows an infected device, so they belong in a SIEM or an IDS, while a DNS blocker gains nothing from them. It works with every format of the live list except `suricata` (`dataset_type=url` only). Filenames `compromised_domains_no_sinkholes.txt`, `compromised_domains_no_sinkholes_hosts.txt`, `compromised_domains_no_sinkholes.csv`, `compromised_domains_no_sinkholes.jsonl` (and `compromised_domains_no_sinkholes_adblock.txt`, `_dnsmasq.txt`, `_unbound.txt`):

```
https://netapi.com/api2/?method=compromised&dataset_type=url&sinkholes=0&format=hosts
```

Without the parameter the list is unchanged and holds every domain.

### Where the domain lists go

- Plain list: DNS blockers (Pi-hole and AdGuard Home blocklists, pfSense pfBlockerNG DNSBL, OPNsense Unbound blocklists,
  MikroTik `/ip dns adlist`, dnsmasq and Unbound).
- `format=hosts`: hosts-file blockers (dnsmasq `addn-hosts`, AdAway, Pi-hole).
- `format=adblock`, `format=dnsmasq`, `format=unbound`: the [DNS blocker formats](#dns-blocker-formats), each rule also
  blocks the subdomains.
- CSV and JSON Lines: a SIEM or threat platform (Splunk, Elastic, MISP, OpenCTI).
- Suricata: the [Suricata ruleset](#suricata-ruleset), the domains and the live IPs in one archive.

A domain listed by mistake can be reported through the [removal form](https://netapi.com/compromised-urls/removal/) (email confirmation, reviewed by NetAPI). Fixed file names of the domain lists: see [Fixed file names](#fixed-file-names).

## Errors

All errors are plain text.

| HTTP | Message |
|---|---|
| 405 | `405 Method Not Allowed: Missing list type.` (`dataset_type` is missing) |
| 405 | `405 Method Not Allowed: Invalid list type.` |
| 405 | `405 Method Not Allowed: format=hosts is available for the domain lists only (dataset_type=url or url-all).` |
| 405 | `405 Method Not Allowed: format=csv, format=jsonl and sinkholes=0 are available for the live domain list only (dataset_type=url).` (sent with `dataset_type=url-all`) |
| 405 | `405 Method Not Allowed: format=adblock, format=dnsmasq and format=unbound are available for the live domain list only (dataset_type=url).` (sent with `url-all`, `ip` or `ip-all`) |
| 503 | `503 Service Unavailable: The list is being rebuilt, try again in a few minutes.` (a list with threat data or in a DNS blocker format is not ready) |
| 405 | `405 Method Not Allowed: window=7d and window=30d work with dataset_type=ip-all (dataset_type=ip is the 48-hour list).` |
| 405 | `405 Method Not Allowed: Invalid window: use 24h, 48h, 7d or 30d.` |
| 405 | `405 Method Not Allowed: Invalid category: use A, B, C or D, separated by commas.` (likewise for `threat`, `country`, `country_not`) |
| 405 | `405 Method Not Allowed: Use country or country_not, not both.` |
| 405 | `405 Method Not Allowed: Invalid min_sensors: a number from 1 to 100.` |
| 503 | `503 Service Unavailable: The list is being rebuilt, try again in a few minutes.` |

## Examples

cURL, the live IP list as an nftables set:

```bash
curl --fail -s "https://netapi.com/api2/?method=compromised&dataset_type=ip&format=nftables" -o netapi.nft
sudo nft -f netapi.nft
```

Python, today's domain blocklist into a set:

```python
import requests

resp = requests.get(
    "https://netapi.com/api2/", params={"method": "compromised", "dataset_type": "url"}, timeout=120
)
resp.raise_for_status()

blocked = {line.strip() for line in resp.text.splitlines() if line and not line.startswith("#")}
print(len(blocked), "domains currently listed")
```

Complete examples in five languages: [examples/](../examples/) (`*-example-compromised.*` for the domain feed, `*-example-compromised-ips.*` for the IP feed with threat data).

## Notes

- The IP feed lists single IPv4 addresses only, no network ranges. `format=cidr` merges neighbouring addresses into blocks.
- An address stays on the live list (`ip`) for 48 hours after its last attack and on `ip-all` for 30 days. Scanners of known research and security companies are not listed.
- `url-all` is historical: a domain there was listed at some point and is not necessarily malicious now. `ip-all` holds the last 30 days only.
- A domain leaves the live list when its source no longer confirms it: the day CERT Polska unblocks it, 48 hours after it leaves a sinkhole nameserver, 48 hours after the link to confirmed phishing is gone.
- The `url` lists contain host names only (registered domains and, where reported, subdomains), no schemes or paths.
- To check a single domain or IP address, use [`compromised-check`](json-api.md) of the JSON API. Per-zone domain lists: [`compromised-zone`](compromised-zone.md). Abuse research by TLD and registrar: [netapi.com/research/](https://netapi.com/research/).
- Web reference: [netapi.com/help/api/#compromised-ips-api](https://netapi.com/help/api/#compromised-ips-api) and [#compromised-domains-api](https://netapi.com/help/api/#compromised-domains-api).
