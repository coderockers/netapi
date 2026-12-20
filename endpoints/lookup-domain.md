# `lookup-domain` — details of one domain

Returns what NetAPI knows about a single registered domain: nameservers, web-server hostname, IP and country, registration and expiration dates, and the registrar.

- **Authentication:** `token`. A free account is enough: 50 lookups a day, more with a [plan](https://netapi.com/plans/).
- **Response:** one CSV row, no header; plain text

## Request

```
GET https://netapi.com/api2/?method=lookup-domain&domain={domain}&token={token}
```

| Parameter | Required | Description |
|---|---|---|
| `domain` | yes | Registered domain name, e.g. `example.com`. Pass the bare domain — no scheme, path or subdomain (anything else is looked up literally and returns `NOT FOUND`). The one exception is a leading `www.`, which is dropped: `www.example.com` is looked up as `example.com`. The last label must be a zone listed in [`zones`](zones.md). Maximum length 199 characters. |
| `token` | yes | Your API token |
| `fields` | no | `full` appends eight more fields to the row (see below). Without it the row is the eleven fields, unchanged. |

## Response

A single line with eleven comma-separated fields:

```
url,dns1,dns2,hostname,ip,ip_country,registered_at,expiring_at,registrar_id,whois_checked_at,compromised
```

| Field | Description |
|---|---|
| `url` | The requested domain. |
| `dns1`, `dns2` | Authoritative nameservers; `dns2` is empty if only one is known. |
| `hostname` | Hostname of the web server. |
| `ip` | IP address of the web server. |
| `ip_country` | Two-letter country code of the server IP. |
| `registered_at` | Registration date, `YYYY-MM-DD`; empty if unknown. |
| `expiring_at` | Expiration date, `YYYY-MM-DD`; empty if unknown. |
| `registrar_id` | Numeric registrar ID; resolve it with [`registrars`](registrars.md). Empty if unknown. |
| `whois_checked_at` | Date of the latest WHOIS/RDAP check of the registration data, `YYYY-MM-DD`; empty if never checked. |
| `compromised` | Status in the [compromised domains feed](https://netapi.com/compromised-urls/): `listed_now` (in the live list), `listed_past` (in the historical list, not now) or empty (in neither list). |

Example (illustrative values):

```
example.com,ns1.example.com,ns2.example.com,web1.example.com,203.0.113.10,US,2015-08-14,2027-08-13,146,2026-10-20,
```

With `fields=full` nine fields follow `compromised`:

```
...,compromised,registrar,dns_provider,dns_provider_domains,asn,network,ip_domains,top1m_rank,last_seen,adult_list
```

| Field | Description |
|---|---|
| `registrar` | Registrar name. |
| `dns_provider`, `dns_provider_domains` | DNS provider behind the nameservers and the number of domains on it; empty if unknown. |
| `asn`, `network` | AS number and name of the network that announces the server IP. |
| `ip_domains` | Number of domains on the same IP. |
| `top1m_rank` | Position in the [NetAPI Top 1M](https://netapi.com/top-1-mln-websites/); empty outside the list. |
| `last_seen` | Date the domain was last seen in its zone, `YYYY-MM-DD`. |
| `adult_list` | `strict` or `extended` when the domain is on the [lists of adult websites](https://netapi.com/list-of-adult-websites/); empty when it is not. |

A field that contains a comma or a space is quoted. Example:

```
github.com,dns1.p08.nsone.net,dns2.p08.nsone.net,lb-140-82-121-3-fra.github.com,140.82.121.3,DE,2007-10-09,2028-10-09,292,2026-11-17,,MarkMonitor,"IBM NS1",3556040,36459,"GitHub, Inc.",7963,11,2026-12-01,
```

If the domain is not in the database the response body is the text `NOT FOUND` with HTTP status 200.

## Errors

| HTTP | Message |
|---|---|
| 401 | `401 Unauthorized: Missing user token.` |
| 403 | `403 Forbidden: Incorrect token.` |
| 403 | `403 Forbidden: Payment under review. Access is enabled after a manual check (usually 2-6 hours).` |
| 429 | `429 Too Many Requests: Daily limit of N requests reached for this method group; resets at 00:00 UTC. Upgrade your plan for higher limits.` or `429 Too Many Requests: Too many requests: limit of N per minute for this method group.` Both come with a `Retry-After` header, see [request limits](../README.md#request-limits) |
| 405 | `405 Method Not Allowed: Missing domain name.` |
| 405 | `405 Method Not Allowed: Invalid domain zone.` — the TLD is not a supported zone |
| 405 | `405 Method Not Allowed: Domain name is too long.` |

## Examples

cURL:

```bash
curl "https://netapi.com/api2/?method=lookup-domain&domain=example.com&token=YOUR_API_TOKEN"

# the same with the eight extra fields (registrar name, DNS provider, network, domains on the IP, Top 1M rank, last seen)
curl "https://netapi.com/api2/?method=lookup-domain&domain=example.com&fields=full&token=YOUR_API_TOKEN"
```

Python (reads the 11-field row and the 19-field row of `fields=full`):

```python
import csv
import requests

FIELDS = ["url", "dns1", "dns2", "hostname", "ip", "ip_country",
          "registered_at", "expiring_at", "registrar_id", "whois_checked_at", "compromised"]
FULL_FIELDS = ["registrar", "dns_provider", "dns_provider_domains", "asn", "network",
               "ip_domains", "top1m_rank", "last_seen", "adult_list"]

resp = requests.get(
    "https://netapi.com/api2/",
    params={"method": "lookup-domain", "domain": "example.com", "token": "YOUR_API_TOKEN",
            "fields": "full"},  # leave "fields" out for the 11-field row
    timeout=30,
)
resp.raise_for_status()

if resp.text.strip() == "NOT FOUND":
    print("not in database")
else:
    row = next(csv.reader([resp.text.strip()]))  # csv handles the quoted fields of fields=full
    names = FIELDS + FULL_FIELDS if len(row) > len(FIELDS) else FIELDS
    print(dict(zip(names, row)))
```

## Notes

- One domain per request; there is no bulk variant. For many domains use the [`download`](download.md) datasets.
- Values reflect the last crawl of the domain, not a live DNS query.
- The same lookup is available in the browser at [netapi.com/lookup-domain/](https://netapi.com/lookup-domain/).
- Web reference: [netapi.com/help/api/#lookup-domain-api](https://netapi.com/help/api/#lookup-domain-api).
