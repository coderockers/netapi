# NetAPI — Domain Data API (v2)

[NetAPI](https://netapi.com/) provides daily-updated domain data as downloadable CSV files and a small set of lookup endpoints: full domain lists for more than 1,500 TLDs, detailed datasets (nameservers, hosting IP, country, emails, phone numbers, Majestic rank), newly registered domains, domains grouped by DNS provider or registrar, and free threat-intelligence feeds: compromised IP addresses caught by NetAPI Nightwatch, our own honeypot network (hourly, with threat data and firewall formats), and compromised domains (phishing confirmed by CERT Polska plus NetAPI's own detection of sinkholed malware domains and phishing infrastructure).

This repository is the official companion to the API. It documents every endpoint, ships an OpenAPI specification and contains ready-to-run examples in cURL, Python, Node.js, Go and PHP.

- **Base URL:** `https://netapi.com/api2/`
- **Transport:** HTTPS, `GET` only, parameters in the query string
- **Response format:** CSV. Downloads are gzip-compressed (`.csv.gz`) unless you pass `format=plain`; list and lookup endpoints return plain text.
- **Web documentation:** [netapi.com/help/api/](https://netapi.com/help/api/) (always the most up-to-date reference) · [FAQ](https://netapi.com/help/faq/)
- **JSON and AI tools:** the same data as JSON at `https://netapi.com/api-json/` ([json-api.md](endpoints/json-api.md)); for Claude, ChatGPT, Cursor and other MCP clients there is the **NetAPI MCP server** `https://mcp.netapi.com/mcp` ([docs](https://netapi.com/help/mcp/) · [source](https://github.com/coderockers/netapi-mcp))

---

## Quick start

```bash
# 1. Which zones are available? (no token needed)
curl "https://netapi.com/api2/?method=zones"

# 2. Download the full .net domain list (requires a token and an active plan)
curl "https://netapi.com/api2/?method=download&zone_tld=net&dataset_type=list&filter_type=active&token=YOUR_API_TOKEN" \
  -o net_active_list.csv.gz
```

Get your API token in the [NetAPI dashboard](https://netapi.com/dashboard/) — sign up with an email address or a Google account, no password required.

---

## Endpoints

All requests go to `https://netapi.com/api2/` and select the operation with the `method` query parameter.

### Reference lists (free, no token)

| Method | Description | Docs |
|---|---|---|
| `zones` | All supported TLDs with daily-update and ccTLD flags | [zones.md](endpoints/zones.md) |
| `dns` | Supported DNS providers (aliases for `download-dns`) | [dns.md](endpoints/dns.md) |
| `registrars` | Known registrars (IDs for `download-whois`) | [registrars.md](endpoints/registrars.md) |

### Downloads (token + active plan)

| Method | Description | Docs |
|---|---|---|
| `download` | Domain list or dataset for one zone or all zones: all active domains, only the new ones or, as a list, the deleted ones | [download.md](endpoints/download.md) |
| `download-dns` | Domains that use a given DNS provider | [download-dns.md](endpoints/download-dns.md) |
| `download-whois` | Domains registered with a given registrar, with registration and expiration dates | [download-whois.md](endpoints/download-whois.md) |

### Lookups (token, a free account gets 50 a day)

| Method | Description | Docs |
|---|---|---|
| `lookup-domain` | Nameservers, hosting IP, country, registration dates, registrar and compromised-feed status of one domain | [lookup-domain.md](endpoints/lookup-domain.md) |
| `lookup-ip` | Domains hosted on one IP address (100 by default, up to 1,000 per request) | [lookup-ip.md](endpoints/lookup-ip.md) |

### Threat intelligence (free, no token)

| Method | Description | Docs |
|---|---|---|
| `compromised` | Compromised IP addresses (NetAPI Nightwatch honeypot network, hourly: plain, CSV / JSON Lines with threat data, ipset / nftables / iptables / MikroTik / CIDR, filters) or compromised domains (daily: plain, hosts, Adblock / dnsmasq / Unbound, CSV / JSON Lines with threat data, without sinkholed domains). IPs: live (48 hours) or last 30 days. Domains: live list or history. Also under fixed file names such as `/api2/netapi-compromised-ips.txt`, and as a Suricata 8 ruleset: `/api2/netapi-suricata.tar.gz` | [compromised.md](endpoints/compromised.md) |
| `compromised-zone` | Currently compromised domains in one TLD | [compromised-zone.md](endpoints/compromised-zone.md) |

### Content filtering (free, no token)

| Method | Description | Docs |
|---|---|---|
| `adult` | Blocklists of adult websites for DNS blockers, routers, parental control and school or office networks, daily: strict (for blocking without a review) and extended, as plain, hosts, Adblock, dnsmasq and Unbound files. Also under fixed file names such as `/api2/netapi-adult-strict.txt` | [adult.md](endpoints/adult.md) |

### JSON API (`/api-json/`)

The same data as JSON documents, for integrations and AI tools: `GET https://netapi.com/api-json/?method=...` (or `/api-json/<method>/?...`), token as `Authorization: Bearer YOUR_API_TOKEN` (or `token=`), errors as `{"error": {"code": "...", "message": "..."}}`. See [json-api.md](endpoints/json-api.md). [`openapi-gpt.yaml`](openapi-gpt.yaml) is a trimmed schema of the keyless and account methods, with one operation per path, for tools that take an OpenAPI 3.1 file (for example ChatGPT custom actions).

| Method | Description | Auth |
|---|---|---|
| `compromised-check` | Is a domain or IP in the compromised feed? (IP addresses are checked against the NetAPI Nightwatch feed) | none |
| `adult-check` | Is a domain on the NetAPI blocklists of adult websites (strict or extended)? | none |
| `search-new` | Newly registered domains (last 1-7 days) that contain a string | none |
| `tld-stats` | Registry, size, new / deleted domains, growth, abuse figures of a TLD | none |
| `domain-rank` | Rank of a domain in the NetAPI Top 1M | none |
| `top-websites`, `top-1m` | Most visited websites of a country (any zone), or a slice of the Top 1M | none |
| `registrar-info`, `dns-provider-info` | Size, rank, abuse rate / market share of a registrar or DNS provider | none |
| `zones` | Every zone with its figures | none |
| `me` | Account, plan and limits behind the token | token |
| `lookup-domain`, `lookup-ip` | JSON versions of the lookups above; the domain lookup also names the DNS provider, the network (AS) of the server and the number of domains on its IP | token (free account: 50 lookups a day) |
| `download-url` | A 24-hour download link instead of the file | token + plan |

### MCP server for AI assistants

`https://mcp.netapi.com/mcp` exposes the JSON API as tools for Claude, ChatGPT, Cursor and any other MCP client: 9 free tools (compromised check, new-domain search, TLD / registrar / DNS-provider statistics, Top 1M ranks, zone list) and, with a NetAPI account, domain and IP lookups (50 a day on a free account). Download links need a plan. Sign in with a NetAPI account through the standard MCP OAuth flow, or use `/mcp/public` without an account (free tools only). Listed in the MCP Registry as `com.netapi/mcp` and in the [ChatGPT plugin directory](https://chatgpt.com/plugins/plugin_asdk_app_6aba38a3e0248191a954e7f73e0e6edd). Docs: [netapi.com/help/mcp/](https://netapi.com/help/mcp/), source and client setup: [coderockers/netapi-mcp](https://github.com/coderockers/netapi-mcp).

### Free datasets outside `/api2/`

| URL | Description | Docs |
|---|---|---|
| `https://netapi.com/netapi_top1mln.csv` | NetAPI Top 1 Million — a free daily ranking of the most popular domains | [top-1m.md](endpoints/top-1m.md) · [dedicated repo](https://github.com/coderockers/top-1mln-websites) |

---

## Authentication

Pass your token as the `token` query parameter:

```
https://netapi.com/api2/?method=lookup-domain&domain=example.com&token=YOUR_API_TOKEN
```

- `zones`, `dns`, `registrars`, `compromised`, `compromised-zone`, `adult`, the free JSON methods (such as `compromised-check` and `adult-check`) and the Top 1M CSV need no token.
- `lookup-domain` and `lookup-ip` need a valid token; a free account is enough (50 lookups a day, an IP lookup returns the first 100 domains of the address), a plan raises the limits.
- `download`, `download-dns` and `download-whois` need a valid token **and an active paid plan**. Detailed datasets (`dataset_type=dataset`) and every file by DNS provider or by registrar (`download-dns`, `download-whois`) require the Plus plan or higher; the Basic plan covers the zone lists only. See [Plans](https://netapi.com/plans/).

Keep your token private: it identifies your account, and every request made with it is logged against that account.

---

## Parameters shared by several endpoints

| Parameter | Values | Used by |
|---|---|---|
| `dataset_type` | `list` — one domain per line · `dataset` — domain plus metadata | `download`, `download-dns`, `download-whois` |
| `filter_type` | `active` — all currently registered domains · `new` — domains first seen in the last 24 hours · `deleted` — domains that dropped out in the last 24 hours (lists only) | `download` |
| `format` | `plain` — uncompressed CSV instead of `.csv.gz` | `download`, `download-dns`, `download-whois` |
| `token` | your API token | see Authentication |

`new` is available for every zone. In country zones whose registry publishes no zone file (such as `.de` or `.uk`) it holds the names first seen publicly on that day, which is usually the day of registration. `deleted` is available for every zone too, as a list only (`dataset_type=list`). Where the registry does not publish its complete zone every day, it holds the names that are no longer delegated in the DNS, see [download.md](endpoints/download.md).

---

## Response format

- Reference lists and downloads are CSV with a header row. Fields that may contain commas (provider names, registrar names, email and phone lists) are double-quoted.
- `lookup-domain` and `lookup-ip` return CSV rows **without** a header. When nothing is found they return the text `NOT FOUND` with HTTP 200.
- `compromised`, `compromised-zone` and `adult` return one entry per line. The plain and hosts files start with one `#` comment line with the list name, the date and the URL of the list's page, for example `# NetAPI.com - currently compromised URLs (2026-12-20). https://netapi.com/compromised-urls/`. With `method=compromised`, `header=0` leaves that line out, and the fixed file names of these lists such as `/api2/netapi-compromised-ips.txt` have no comment line. The fixed file names of the adult lists keep it.
- The Adblock files start with `!` header lines: `Title`, `Description`, `Homepage`, `License`, `Expires` and `Last modified`. The dnsmasq files start with two `#` lines (list name, date and format, then the page URL and the license). The Unbound files start with the same two `#` lines and a `server:` line. Blockers read these lines as comments, so they stay under the fixed file names too. The adult lists follow the same scheme, see [adult.md](endpoints/adult.md).
- The live domain list and the IP lists also come as CSV / JSON Lines with threat data, the IP lists in firewall formats too (`format=csv|jsonl|ipset|nftables|iptables|mikrotik|cidr`), see [compromised.md](endpoints/compromised.md).
- Downloads are served as `application/octet-stream` with a `Content-Disposition` filename, e.g. `net_active_list.csv.gz`.
- Plain-text downloads can be very large (the `.com` dataset is several gigabytes uncompressed). Use `format=plain` only when you really need it.

### Dataset columns

Zone datasets (`download`):

```
url,majestic_rank,dns1,dns2,hostname,emails,phones,ip,ip_country,registered_at,expiring_at,registrar,whois_checked_at,netapi_rank
```

DNS-provider datasets (`download-dns`):

```
url,majestic_rank,dns1,dns2,hostname,emails,phones,ip,ip_country,netapi_rank
```

Registrar datasets (`download-whois`):

```
registrar,url,registered_at,expiring_at,majestic_rank,emails,phones,ip,ip_country,netapi_rank
```

| Column | Meaning |
|---|---|
| `url` | domain name |
| `majestic_rank` | Majestic rank, integer; empty if not ranked |
| `dns1`, `dns2` | authoritative nameservers |
| `hostname` | hostname of the web server |
| `emails`, `phones` | contact details found on the website; comma-separated inside one quoted field |
| `ip` | web server IP address |
| `ip_country` | two-letter country code of the server IP (geolocation) |
| `registrar` | sponsoring registrar (legal entity name); empty where the registry publishes none |
| `registered_at`, `expiring_at` | registration and expiration dates, `YYYY-MM-DD`; empty where the registry publishes none |
| `whois_checked_at` | date of the latest WHOIS/RDAP check of the registration data, `YYYY-MM-DD` (zone datasets) |
| `netapi_rank` | position in the [NetAPI Top 1M](https://netapi.com/top-1-mln-websites/) (1 = most popular), integer; empty if the domain is not in the list; the last column of every dataset |

---

## Errors

Errors are returned as a short plain-text message with a matching HTTP status code:

| HTTP | Message | Meaning |
|---|---|---|
| 401 | `401 Unauthorized: Missing user token.` | `token` is missing on an endpoint that requires it |
| 403 | `403 Forbidden: Incorrect token.` | the token does not belong to any account |
| 403 | `403 Forbidden: Payment under review. Access is enabled after a manual check (usually 2-6 hours).` | the first payment of the account is still being checked |
| 403 | `403 Forbidden: No active/paid plan.` | download requested without an active plan |
| 403 | `403 Forbidden: Your current plan does not include detailed datasets.` | `dataset_type=dataset` on the Basic plan |
| 403 | `403 Forbidden: Your current plan does not include domains by DNS provider (Plus or Pro required).` (or `by registrar`) | `download-dns` / `download-whois` lists on the Basic plan |
| 404 | `404 Not Found: File not found. …` | the requested file is not on the server (for example, a zone that has no `new` list yet) |
| 405 | `405 Method Not Allowed: Missing API method.` | `method` is missing |
| 405 | `405 Method Not Allowed: Unsupported method (…).` | unknown `method` |
| 405 | `405 Method Not Allowed: Missing …` / `Invalid …` | a required parameter is missing or has an unknown value |
| 429 | `429 Too Many Requests: Daily limit of N requests reached for this method group; resets at 00:00 UTC. Upgrade your plan for higher limits.` or `429 Too Many Requests: Too many requests: limit of N per minute for this method group.` | a request limit of your account is reached; the `Retry-After` header says when to retry (see [Request limits](#request-limits)) |

Each endpoint page lists the exact messages it can return.

---

## Request limits

Limits are counted per account (per IP address without a token) and reset at 00:00 UTC. Downloads = `download`, `download-dns`, `download-whois`, `download-url`; lookups = `lookup-domain`, `lookup-ip`; statistics = `tld-stats`, `registrar-info`, `dns-provider-info`. The JSON API and the MCP server share these counters.

| Access | Free JSON methods | Statistics | Lists (`top-websites`, `top-1m`) | `search-new` | Lookups | Downloads |
|---|---|---|---|---|---|---|
| No token | 30 / min, 1,000 / day | 10 / min, 20 / day | 10 / min, 200 / day | 6 / min, 50 / day, 100 rows | — | — |
| Token, no plan | 60 / min, 5,000 / day | 60 / min, 50 / day | 60 / min, 1,000 / day | 60 / min, 100 / day, 500 rows | 60 / min, 50 / day | — |
| Basic | 60 / min | 60 / min | 60 / min | 500 / day, 1,000 rows | 1,000 / day | 300 / day |
| Plus | 80 / min | 80 / min | 80 / min | 3,000 / day, 5,000 rows | 3,000 / day | 1,000 / day |
| Pro | 150 / min | 150 / min | 150 / min | 10,000 / day, 5,000 rows | 10,000 / day | 3,000 / day |

`top-websites` and `top-1m` return at most 100 rows per request without a token and 1,000 with one. Accounts younger than 48 hours have lower daily caps.

---

## Examples

| File | What it does |
|---|---|
| [examples/curl-example.sh](examples/curl-example.sh) | download a zone list with cURL |
| [examples/curl-example-compromised.sh](examples/curl-example-compromised.sh) | fetch the current compromised-domain feed |
| [examples/python-example.py](examples/python-example.py) | download a zone dataset and stream it row by row without unpacking to disk |
| [examples/python-example-compromised.py](examples/python-example-compromised.py) | read the compromised feed |
| [examples/python-example-top1m.py](examples/python-example-top1m.py) | load the Top 1M ranking and look up a domain's rank |
| [examples/node-example.js](examples/node-example.js) | download a zone list in Node.js 18+ and stream it through zlib (no dependencies) |
| [examples/node-example-compromised.js](examples/node-example-compromised.js) | read the compromised feed in Node.js |
| [examples/go-example.go](examples/go-example.go) | download a zone list in Go and stream it through `compress/gzip` (standard library only; `go run examples/go-example.go`) |
| [examples/go-example-compromised.go](examples/go-example-compromised.go) | read the compromised feed in Go |
| [examples/php-example.php](examples/php-example.php) | download and decompress a zone list in PHP |
| [examples/php-example-compromised.php](examples/php-example-compromised.php) | read the compromised feed in PHP |
| [examples/curl-example-compromised-ips.sh](examples/curl-example-compromised-ips.sh) | compromised IPs: the live list as an nftables set and a filtered CSV with threat data |
| [examples/python-example-compromised-ips.py](examples/python-example-compromised-ips.py) | compromised IPs with threat data (JSON Lines), streamed line by line |
| [examples/node-example-compromised-ips.js](examples/node-example-compromised-ips.js) | the same in Node.js 18+ |
| [examples/go-example-compromised-ips.go](examples/go-example-compromised-ips.go) | the same in Go (`go run examples/go-example-compromised-ips.go`) |
| [examples/php-example-compromised-ips.php](examples/php-example-compromised-ips.php) | the same in PHP |
| [examples/curl-example-adult.sh](examples/curl-example-adult.sh) | download the strict blocklist of adult websites, as a plain list and as a dnsmasq config |
| [examples/curl-example-json.sh](examples/curl-example-json.sh) | JSON API with cURL: one request for every method |
| [examples/python-example-json.py](examples/python-example-json.py) | JSON API in Python (standard library) |
| [examples/node-example-json.js](examples/node-example-json.js) | JSON API in Node.js 18+ |
| [examples/go-example-json.go](examples/go-example-json.go) | JSON API in Go (`go run examples/go-example-json.go`) |
| [examples/php-example-json.php](examples/php-example-json.php) | JSON API in PHP |

---

## OpenAPI

[openapi.yaml](openapi.yaml) describes the API in OpenAPI 3.0 format. Because all operations share one path and are selected with the `method` parameter, the specification exposes a single `GET /api2/` operation whose `method` enum and parameter descriptions cover every endpoint, plus `GET /api-json/` (the JSON API) and the Top 1M download.

---

## Data updates and coverage

- All zones are updated every day. For the gTLDs and some ccTLDs (such as `.ru`, `.sk` or `.ch`) the registry publishes the complete zone daily, and the lists follow it.
- Most ccTLDs, including large ones such as `.de` or `.uk`, have no public zone file and are updated daily with the domains NetAPI finds. Their `new` list holds the names first seen publicly on that day, which is usually the day of registration, and their `deleted` list the names that are no longer delegated in the DNS.
- DNS-provider and registrar datasets, the compromised domain feed, the adult website blocklists and the Top 1M ranking are rebuilt daily. The compromised IP feed is rebuilt every hour.
- `zones`, `dns` and `registrars` return live counts, so the numbers change from day to day.

## Crawler

Website metadata (hostname, emails, phone numbers) is collected by our crawler, which identifies itself as `NetAPI/1.1 (+https://netapi.com/bot.html)` and honors `robots.txt`. See [netapi.com/bot.html](https://netapi.com/bot.html) for details and opt-out instructions.

## Licensing

- Paid downloads and lookups are licensed under the [NetAPI Terms of Service](https://netapi.com/tos/).
- The free datasets (the compromised feeds, the adult website blocklists and the Top 1M ranking) are released under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Please credit NetAPI with a link to `https://netapi.com/` when you use them.
- The contents of this repository (documentation, specification, example code) are released under the [MIT License](LICENSE).

## Support

- Questions about the API or your account: [netapi.com/contact-us/](https://netapi.com/contact-us/)
- Mistakes in this documentation: open an issue or a pull request in this repository.

## Mirror

A read-only copy of this repository is on GitLab: https://gitlab.com/netapi-com/netapi (synced on every push). Issues and pull requests here, please.
