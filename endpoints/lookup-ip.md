# `lookup-ip` — domains hosted on one IP address

Reverse-IP lookup: returns the domains whose websites resolved to the given IPv4 address at the last crawl, with their hostname and nameservers, and on request registrar, dates, Top 1M rank and compromised status.

- **Authentication:** `token`. A free account is enough: 50 lookups a day and the first 100 domains of an address; a [plan](https://netapi.com/plans/) raises both (up to 1,000 domains).
- **Response:** CSV rows, no header; plain text. 100 domains by default, up to 1,000 per request.
- **Limits:** every request counts as one lookup in the [daily limit](../README.md#request-limits), whatever its size.

## Request

```
GET https://netapi.com/api2/?method=lookup-ip&ip={ip}&token={token}[&limit={1-1000}][&page={n}][&fields=full]
```

| Parameter | Required | Description |
|---|---|---|
| `ip` | yes | IPv4 address, e.g. `172.67.69.160`. Maximum length 99 characters. |
| `token` | yes | Your API token |
| `limit` | no | Domains per request, 1 to 1000 (1 to 100 on a free account). Default 100. |
| `page` | no | Page of `limit` domains, from 1. Pages reach up to the first 1,000 domains of the address. |
| `fields` | no | `full` adds six columns after `dns2` (see below). |

**Order.** Without `limit`, `page` or `fields` the domains come by zone and name (the order this method always had). With any of them, the most popular domains come first (NetAPI Top 1M rank, then Majestic rank) when the address hosts up to 1,000 domains; above that the zone with the most domains on the address comes first, names in order inside a zone. On a free account the answer always has this second order, with or without the parameters.

## Response

One line per domain:

```
url,hostname,dns1,dns2
```

With `fields=full`:

```
url,hostname,dns1,dns2,registrar,registered_on,expires_on,top1m_rank,in_compromised_feed,last_checked_on
```

| Field | Description |
|---|---|
| `url` | Domain hosted on the IP. |
| `hostname` | Web-server hostname recorded for that domain. |
| `dns1`, `dns2` | Authoritative nameservers of the domain; `dns2` is empty if only one is known. |
| `registrar` | `fields=full`: registrar (brand name); `Registry operator` when the registry acts as registrar; empty when unknown. Quoted when it contains a comma. |
| `registered_on`, `expires_on` | `fields=full`: registration and expiration date, `YYYY-MM-DD`, empty when unknown. |
| `top1m_rank` | `fields=full`: rank in the NetAPI Top 1M, empty outside it. |
| `in_compromised_feed` | `fields=full`: `1` when the domain is in the live compromised domain list, otherwise `0`. |
| `last_checked_on` | `fields=full`: date of our last check of the domain, `YYYY-MM-DD`. |

Example (illustrative values):

```
example.com,web1.example.com,ns1.example.com,ns2.example.com
example-shop.com,web1.example.com,ns1.example.com,ns2.example.com
```

With `fields=full`:

```
example.com,web1.example.com,ns1.example.com,ns2.example.com,"Example Registrar, Inc.",2015-08-14,2027-08-13,48211,0,2026-11-29
```

If no domain is known for the IP, or the page is past the last domain, the response body is the text `NOT FOUND` with HTTP status 200.

## Errors

| HTTP | Message |
|---|---|
| 401 | `401 Unauthorized: Missing user token.` |
| 403 | `403 Forbidden: Incorrect token.` |
| 403 | `403 Forbidden: Payment under review. Access is enabled after a manual check (usually 2-6 hours).` |
| 429 | `429 Too Many Requests: Daily limit of N requests reached for this method group; resets at 00:00 UTC. Upgrade your plan for higher limits.` or `429 Too Many Requests: Too many requests: limit of N per minute for this method group.` Both come with a `Retry-After` header, see [request limits](../README.md#request-limits) |
| 405 | `405 Method Not Allowed: Missing IP.` |
| 405 | `405 Method Not Allowed: IP address is too long.` |
| 503 | `503 Service Unavailable: The lookup is not available at the moment, please try again in a few minutes.` (the index cannot be read. Sent for requests with `limit`, `page` or `fields`, and for every request of a free account) |

## Examples

cURL:

```bash
curl "https://netapi.com/api2/?method=lookup-ip&ip=172.67.69.160&token=YOUR_API_TOKEN"

# up to 1,000 domains with registrar, dates, rank and compromised status
curl "https://netapi.com/api2/?method=lookup-ip&ip=172.67.69.160&limit=1000&fields=full&token=YOUR_API_TOKEN"
```

Python:

```python
import csv
import io
import requests

resp = requests.get(
    "https://netapi.com/api2/",
    params={"method": "lookup-ip", "ip": "172.67.69.160", "token": "YOUR_API_TOKEN",
            "limit": 1000, "fields": "full"},
    timeout=60,
)
resp.raise_for_status()

if resp.text.strip() == "NOT FOUND":
    print("no domains known for this IP")
else:
    for row in csv.reader(io.StringIO(resp.text)):
        url, hostname, dns1, dns2, registrar, registered_on, expires_on, top1m_rank, compromised, checked = row
        print(url, registrar, registered_on, top1m_rank or "-", "compromised" if compromised == "1" else "")
```

## Notes

- At most the first 1,000 domains of an address can be read; shared hosting and platform addresses can carry millions. Use the domain datasets ([`download`](download.md), `ip` column) if you need every domain on an address.
- IPv4 only: an IPv6 address answers `NOT FOUND`.
- The JSON version ([json-api.md](json-api.md)) adds the network (AS number and name), the country and the /24 of the address.
- Results reflect the crawler index, not a live PTR query.
- The same lookup is available in the browser at [netapi.com/lookup-ip/](https://netapi.com/lookup-ip/).
- Web reference: [netapi.com/help/api/#lookup-ip-api](https://netapi.com/help/api/#lookup-ip-api).
