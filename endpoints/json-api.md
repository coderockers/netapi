# JSON API — `/api-json/`

The same data as the CSV API, as JSON documents. Built for integrations and AI tools; the [NetAPI MCP server](https://netapi.com/help/mcp/) (`https://mcp.netapi.com/mcp`, source: [coderockers/netapi-mcp](https://github.com/coderockers/netapi-mcp)) is a thin layer over these methods. Web reference with an example answer for every method: [netapi.com/help/api/](https://netapi.com/help/api/).

```
GET https://netapi.com/api-json/?method=<method>&<parameters>
Authorization: Bearer YOUR_API_TOKEN        (optional for the free methods; or token=... in the query)
```

The method can also be the path: `GET https://netapi.com/api-json/tld-stats/?tld=de` is the same call (one path per method; [`openapi-gpt.yaml`](../openapi-gpt.yaml) describes the JSON API this way for GPT Actions and other OpenAPI tools).

Answers are JSON (`Content-Type: application/json`). Errors are JSON as well, with the matching HTTP status:

```json
{"error": {"code": "rate_limited", "message": "Too many requests: limit of 6 per minute for this method group.", "retry_after": 60}}
```

| HTTP | `code` | Meaning |
|---|---|---|
| 400 | `missing_parameter`, `invalid_value`, `invalid_domain`, `invalid_ip`, `invalid_tld`, `invalid_query`, `query_too_short`, `invalid_parameter` | a parameter is missing or wrong |
| 401 | `missing_token` | the method needs a token; `invalid_token` for an expired OAuth token |
| 403 | `invalid_token`, `no_plan`, `plan_too_low`, `payment_under_review`, `account_blocked` | the token is wrong, the plan does not cover the method, the first payment is still being checked or the account is blocked |
| 404 | `unknown_method`, `invalid_tld`, `invalid_country`, `not_found`, `file_not_found`, `not_available` | nothing to return |
| 429 | `rate_limited` | a request limit is reached; `retry_after` seconds, `Retry-After` header |
| 503 | `unavailable` | the new-domains index (`search-new`), the IP index (`lookup-ip`) or the adult website blocklists (`adult-check`) cannot be read at the moment, retry in a few minutes |

Public statistics answer with `Cache-Control: public, max-age=3600` (`compromised-check`: `max-age=300`); everything else is `no-store`. CORS is open for GET.

## Free methods (no token; a token raises the limits)

| method | parameters | answer |
|---|---|---|
| `compromised-check` | `value` = domain, hostname, URL or IP | `listed_now` (a domain: in the current list, an IP: seen in the last 48 h), `listed_ever` (an IP: within the last 30 days), `first_seen`, `last_seen`, `block_reason`, `threat_type` (how a domain got into the list: `cert-polska`, `sinkhole-ns` or `related-phishing`; `null` for an IP), `registrar`; parent domains of a hostname are tried too (`matched_value`). An IP address is checked against the compromised IP feed of NetAPI Nightwatch, NetAPI's honeypot network (`block_reason` such as `NetAPI network sensors: service exploit`) |
| `adult-check` | `value` = domain, hostname or URL (not an IP) | `listed`, `list` (`strict`, `extended` or null: a domain of the strict list is answered as `strict`, it is on the extended list too), `matched_value` (the parent domain when a host name matched through it), `lists_updated_at`, `note`, `lists` (page and file URLs) |
| `search-new` | `q` (4+ characters), `days` 1-7 (default 1), `tld`, `match` = `contains` \| `starts`, `limit` (default 50, up to the row cap of the access level in the table below) | `results[]` (`domain`, `tld`, `added_on`), `truncated`. Every zone; in country zones without a public zone file the names first seen publicly on that day, usually the day of registration |
| `tld-stats` | `tld` | registry, `domains`, `domains_note` (zones without a public zone file: the count is what NetAPI has found), `new_24h`, `new_basis` (see `zones`), `deleted_24h`, `change` over 7/30/90/365 days, `rank_by_size`, `compromised`, `top_1m`, `policies`, `description` |
| `domain-rank` | `domain` | `rank` in the NetAPI Top 1M, `rank_in_tld` |
| `top-websites` | `country` (name or two-letter code), `limit` (default 10, up to 100 without a token and 1,000 with one), `offset` (offset + limit ≤ 1,000) | the 1,000 websites users in that country visit most, on any zone: `rank` (in the country), `global_rank` (NetAPI Top 1M); monthly traffic data |
| `top-1m` | `limit` (default 10, up to 100 without a token and 1,000 with one), `offset` (the rank to start after, up to 999,999) | slice of the Top 1M: `results[]` (`rank`, `domain`), `snapshot_date` |
| `registrar-info` | `q` = name, brand or id | `domains`, `rank_by_size`, `abuse` (compromised domains, rate, overall rate), `page`, `other_matches` |
| `dns-provider-info` | `q` = alias, name or nameserver root | `domains`, `market_share` (share, rank, 30-day and 1-year change), `page`, `other_matches` |
| `zones` | `min_domains`, `cctld` = `1` \| `0` | every zone: `domains`, `new_24h`, `new_basis` (`registry` = new in the zone file or registry list, `first_seen` = first seen publicly on that day, usually the day of registration), `deleted_24h`, `updated_daily`, `page` |
| `me` | token required | `plan`, `tier`, `limits`, `auth` (`api_token` or `oauth`) |

Examples:

```
https://netapi.com/api-json/?method=compromised-check&value=example.com
https://netapi.com/api-json/?method=adult-check&value=example.com
https://netapi.com/api-json/?method=search-new&q=crypto&days=3&limit=20
https://netapi.com/api-json/?method=tld-stats&tld=de
https://netapi.com/api-json/?method=domain-rank&domain=github.com
https://netapi.com/api-json/?method=top-websites&country=de&limit=10
https://netapi.com/api-json/?method=top-1m&limit=10
https://netapi.com/api-json/?method=registrar-info&q=namecheap
https://netapi.com/api-json/?method=dns-provider-info&q=cloudflare
https://netapi.com/api-json/?method=zones&min_domains=5000000
```

## Methods that need a token

`lookup-domain` and `lookup-ip` work with a free account: 50 lookups a day, and an IP lookup returns the first 100 domains of the address. A plan raises both. `download-url` needs a plan.

| method | parameters | answer |
|---|---|---|
| `lookup-domain` | `domain` | `domain`, `tld`, `found`, `dns[]`, `dns_provider` (`name`, `page`, `domains`: the DNS provider behind the nameservers, null when unknown), `hostname`, `ip`, `ip_country`, `network` (`asn`, `name` of the network that announces the IP), `ip_domains` (domains on the same IP), `top1m_rank` (NetAPI Top 1M position, null outside the list), `registered_on`, `expires_on`, `registrar`, `whois_checked_on`, `last_seen` (the day the domain was last seen in its zone), `in_compromised_feed` (listed in the compromised feed right now), `adult_list` (`strict` or `extended` when the domain is on the lists of adult websites, null when it is not), `zone_page`. With `found: false` (the domain is not in the data) only `domain`, `tld`, `note` and `zone_page` come back |
| `lookup-ip` | `ip`; `limit` (1-1000, default 100, up to 100 on a free account), `page` | IPv4: `found`, `total`, `limit`, `page`, `pages`, `order` (`popularity` \| `zone`), `network` (`asn`, `name`), `country`, `subnet` (`network`, `domains`, `domains_capped` = the /24 count stopped at 1,000,000, `addresses`) and `domains[]` with `domain`, `hostname`, `dns[]`, `registrar`, `registered_on`, `expires_on`, `top1m_rank`, `in_compromised_feed`, `last_checked_on`. Up to 1,000 domains of an address (the first 100 on a free account), most popular first when it hosts up to 1,000 |
| `download-url` | one of `zone_tld` (or `all-zones`), `dns_alias` (from `dns-provider-info`), `registrar_id` (from `registrar-info`); `dataset_type` = `list` \| `dataset`; `filter_type` = `active` \| `new` \| `deleted` (zones only, default `active`); `format` = `gz` \| `plain` | `download_url` valid 24 hours, `file_name`, `size_bytes`, `file_date`, `columns` — the same rules as [download](download.md), [download-dns](download-dns.md) and [download-whois](download-whois.md) (zone lists with any plan; datasets and the files by DNS provider or registrar need Plus or Pro; deleted lists only for zones whose registry publishes the complete zone daily) |

Examples (send them with the header `Authorization: Bearer YOUR_API_TOKEN`). `me`, listed in the table above, needs the token too:

```
https://netapi.com/api-json/?method=me
https://netapi.com/api-json/?method=lookup-domain&domain=github.com
https://netapi.com/api-json/?method=lookup-ip&ip=172.67.69.160&limit=10
https://netapi.com/api-json/?method=download-url&zone_tld=net&dataset_type=list
```

## Request limits

Counted per account (per IP address without a token), reset at 00:00 UTC, shared with the CSV API and the MCP server.

| Access | Free methods | Statistics | `top-websites`, `top-1m` | `search-new` | Lookups | Downloads |
|---|---|---|---|---|---|---|
| No token | 30 / min, 1,000 / day | 10 / min, 20 / day | 10 / min, 200 / day | 6 / min, 50 / day, 100 rows | — | — |
| Token, no plan | 60 / min, 5,000 / day | 60 / min, 50 / day | 60 / min, 1,000 / day | 60 / min, 100 / day, 500 rows | 60 / min, 50 / day | — |
| Basic | 60 / min | 60 / min | 60 / min | 500 / day, 1,000 rows | 1,000 / day | 300 / day |
| Plus | 80 / min | 80 / min | 80 / min | 3,000 / day, 5,000 rows | 3,000 / day | 1,000 / day |
| Pro | 150 / min | 150 / min | 150 / min | 10,000 / day, 5,000 rows | 10,000 / day | 3,000 / day |

`top-websites` and `top-1m` return at most 100 rows per request without a token and 1,000 with one. Accounts younger than 48 hours have lower daily caps.

Examples in [examples/](../examples/): `curl-example-json.sh`, `python-example-json.py`, `node-example-json.js`, `go-example-json.go`, `php-example-json.php`.
