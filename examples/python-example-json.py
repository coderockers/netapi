#!/usr/bin/env python3
"""NetAPI JSON API (/api-json/): JSON answers for integrations and AI tools.

Free methods need no token. The lookups and "me" need a token (a free account is enough,
50 lookups a day), download links need a plan. The token goes into a Bearer header.
Standard library only.
"""

import json
import sys
import urllib.error
import urllib.parse
import urllib.request

TOKEN = "YOUR_API_TOKEN"
BASE = "https://netapi.com/api-json/"


def call(method: str, token: str | None = None, soft: bool = False, **params) -> dict | None:
    """Run one method. An API error ends the script. With soft=True it is printed and None is returned."""
    query = urllib.parse.urlencode({"method": method, **{k: v for k, v in params.items() if v is not None}})
    request = urllib.request.Request(BASE + "?" + query, headers={"Accept": "application/json"})
    if token:
        request.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(request, timeout=60) as response:
            return json.load(response)
    except urllib.error.HTTPError as error:
        # errors are JSON too: {"error": {"code": "...", "message": "..."}}
        body = json.load(error)
        code = body.get("error", {}).get("code")
        message = body.get("error", {}).get("message")
        if error.code == 429:
            print(f"rate limited, retry after {body['error'].get('retry_after')} s", file=sys.stderr)
        if soft:
            print(f"{method}: {error.code} {code}: {message}", file=sys.stderr)
            return None
        raise SystemExit(f"{error.code} {code}: {message}")


# 1. compromised check (free)
check = call("compromised-check", value="example.com")
print("example.com listed now:", check["listed_now"], "| ever:", check["listed_ever"])

# 2. adult website blocklists check (free, list is "strict", "extended" or None)
adult = call("adult-check", value="example.com")
print("example.com on the adult blocklists:", adult["listed"], "| list:", adult["list"])

# 3. newly registered domains containing "crypto" (free)
new = call("search-new", q="crypto", days=3, limit=5)
for row in new["results"]:
    print(row["added_on"], row["domain"])
if new["truncated"]:
    print("more results available:", new["note"])

# 4. TLD statistics (free)
stats = call("tld-stats", tld="de")
print(".de domains:", stats["domains"], "| registry:", stats["registry"])

# 5. rank of a domain in the NetAPI Top 1M (free, rank is None outside the list)
rank = call("domain-rank", domain="github.com")
print("github.com rank:", rank["rank"], "| inside .com:", rank["rank_in_tld"])

# 6. the websites users in a country visit most (free, global_rank is None outside the Top 1M)
top = call("top-websites", country="de", limit=5)
print("most visited in", top["country"], "| data of", top["data_month"])
for row in top["results"]:
    print(row["rank"], row["domain"], "| global rank:", row["global_rank"])

# 7. a slice of the NetAPI Top 1M (free)
top1m = call("top-1m", limit=5)
print("Top 1M starts with:", [row["domain"] for row in top1m["results"]])

# 8. a registrar (free)
registrar = call("registrar-info", q="namecheap")
print(registrar["name"], "| id:", registrar["id"], "| domains:", registrar["domains"],
      "| rank by size:", registrar["rank_by_size"])

# 9. a DNS provider (free, market_share is None when the provider is outside the market statistics)
provider = call("dns-provider-info", q="cloudflare")
share = provider["market_share"] or {}
print(provider["name"], "| domains:", provider["domains"], "| market share, %:", share.get("share_pct"))

# 10. every zone with at least 5 million domains (free)
zones = call("zones", min_domains=5000000)
print(zones["count"], "of", zones["zones_total"], "zones:", [zone["tld"] for zone in zones["zones"]])

# The methods below need a token. With soft=True an error (wrong token, limit reached, no plan)
# is printed and the script goes on.

# 11. domain lookup (a free account gets 50 lookups a day)
lookup = call("lookup-domain", token=TOKEN, soft=True, domain="example.com")
if lookup:
    print("nameservers:", lookup.get("dns"), "| expires:", lookup.get("expires_on"))

# 12. domains on an IP address (a free account sees the first 100 domains of an address)
reverse = call("lookup-ip", token=TOKEN, soft=True, ip="172.67.69.160", limit=5)
if reverse:
    print(reverse["total"], "domains on the address, the first:", [row["domain"] for row in reverse["domains"]])

# 13. the account behind the token (a limit is None when there is none)
me = call("me", token=TOKEN, soft=True)
if me:
    print("tier:", me["tier"], "| lookups a day:", me["limits"]["lookup"]["per_day"])

# 14. a 24-hour download link for the .net domain list (needs a plan)
link = call("download-url", token=TOKEN, soft=True, zone_tld="net", dataset_type="list")
if link:
    print(link["file_name"], "|", link["size_bytes"], "bytes |", link["download_url"])
