# `adult` - lists of adult websites (free)

Two lists of adult websites for DNS blockers, parental control and content filtering, rebuilt once a day:

- **strict** - websites with strong evidence, meant for blocking without a review
- **extended** - the strict list plus a broader, less certain part. It already contains every domain of the strict list, so load one of the two, not both

Our crawler, NetAPI Bot, fetches the homepage of each website and looks for evidence there: labels the site puts on itself such as the RTA label or an adult rating meta tag, statements that adult sites publish, adult advertising and payment services built into the page, and explicit wording in the page title. Several independent signs at once put a website on the strict list. One sign alone puts it on the extended list only. A domain that only redirects to an adult website on another domain is never put on the strict list. Popular websites are listed only on strong evidence or after a manual review.

- **Authentication:** none
- **Response:** plain text, one domain (or one rule) per line, served as a file download
- **Updates:** once a day
- **License:** [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), also for commercial use, with a link to [the list page](https://netapi.com/list-of-adult-websites/) wherever the data is shown or shared
- **Page:** [netapi.com/list-of-adult-websites/](https://netapi.com/list-of-adult-websites/) (counts, chart, check form, removal requests)

## Request

```
GET https://netapi.com/api2/?method=adult&list={strict|extended}[&format={plain|hosts|adblock|dnsmasq|unbound}]
```

| Parameter | Required | Description |
|---|---|---|
| `list` | yes | `strict` or `extended` |
| `format` | no | `plain` (default): one domain per line, sorted. `hosts`: a `0.0.0.0 domain` line for each domain and one for its `www` name. `adblock`: one `\|\|domain^` rule per domain for AdGuard Home, AdGuard and uBlock Origin. `dnsmasq`: one `address=/domain/#` line per domain. `unbound`: one `local-zone: "domain." always_nxdomain` line per domain after a `server:` line. The Adblock, dnsmasq and Unbound rules also block the subdomains |

## Fixed file names

The same files have fixed URLs, handy for blocker configs and scripts:

| List | plain | hosts | Adblock | dnsmasq | Unbound |
|---|---|---|---|---|---|
| strict | [netapi-adult-strict.txt](https://netapi.com/api2/netapi-adult-strict.txt) | [-hosts](https://netapi.com/api2/netapi-adult-strict-hosts.txt) | [-adblock](https://netapi.com/api2/netapi-adult-strict-adblock.txt) | [-dnsmasq](https://netapi.com/api2/netapi-adult-strict-dnsmasq.txt) | [-unbound](https://netapi.com/api2/netapi-adult-strict-unbound.txt) |
| extended | [netapi-adult-extended.txt](https://netapi.com/api2/netapi-adult-extended.txt) | [-hosts](https://netapi.com/api2/netapi-adult-extended-hosts.txt) | [-adblock](https://netapi.com/api2/netapi-adult-extended-adblock.txt) | [-dnsmasq](https://netapi.com/api2/netapi-adult-extended-dnsmasq.txt) | [-unbound](https://netapi.com/api2/netapi-adult-extended-unbound.txt) |

## Response

Every file starts with comment lines that name the list, its date and its page (`#`, in the Adblock file `!`). Domains are lower case, IDN names in punycode.

```
# NetAPI.com - adult websites, strict list (2026-12-20). https://netapi.com/list-of-adult-websites/
0-pussy.vip
000351.xyz
```

## Errors

| HTTP | Message |
|---|---|
| 405 | `list` is missing or not `strict` / `extended`, or `format` is unknown |
| 503 | the list is not available right now (no fresh file), try again later |

## Checking one domain

[`adult-check`](json-api.md) of the JSON API answers whether a domain or host name is on the strict list, on the extended list only, or on neither. A host name is also matched by its parent domains.

```
GET https://netapi.com/api-json/?method=adult-check&value=www.example.com
```

## Examples

cURL:

```bash
curl -fsS -o netapi-adult-strict.txt https://netapi.com/api2/netapi-adult-strict.txt
```

Pi-hole: add `https://netapi.com/api2/netapi-adult-strict.txt` under Lists (Adlists in older versions), then run `pihole -g`.

dnsmasq:

```bash
curl -fsS -o /etc/dnsmasq.d/netapi-adult.conf https://netapi.com/api2/netapi-adult-strict-dnsmasq.txt && systemctl restart dnsmasq
```

Unbound:

```bash
curl -fsS -o /etc/unbound/netapi-adult.conf https://netapi.com/api2/netapi-adult-strict-unbound.txt
# in unbound.conf
include: /etc/unbound/netapi-adult.conf
```

A website listed by mistake can be reported on the [removal page](https://netapi.com/list-of-adult-websites/removal/).
