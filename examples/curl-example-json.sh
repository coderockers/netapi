#!/usr/bin/env bash
# NetAPI JSON API (/api-json/): JSON answers for integrations and AI tools.
# Free methods need no token. The lookups and "me" need a token (a free account is enough, 50 lookups a day),
# download links need a plan. The token goes into a Bearer header.
set -euo pipefail

TOKEN="YOUR_API_TOKEN"
BASE="https://netapi.com/api-json/"

# 1. Is a domain in the compromised feed? (free)
curl -sS "${BASE}?method=compromised-check&value=example.com"
echo

# 2. Is a domain on the NetAPI blocklists of adult websites, strict or extended? (free)
curl -sS "${BASE}?method=adult-check&value=example.com"
echo

# 3. Domains registered in the last 3 days that contain "crypto" (free, 100 results per call without a token)
curl -sS "${BASE}?method=search-new&q=crypto&days=3&limit=5"
echo

# 4. Statistics of a zone (free)
curl -sS "${BASE}?method=tld-stats&tld=de"
echo

# 5. Rank of a domain in the NetAPI Top 1M (free)
curl -sS "${BASE}?method=domain-rank&domain=github.com"
echo

# 6. The websites users in a country visit most (free, 100 rows per call without a token)
curl -sS "${BASE}?method=top-websites&country=de&limit=5"
echo

# 7. A slice of the NetAPI Top 1M (free)
curl -sS "${BASE}?method=top-1m&limit=5"
echo

# 8. A registrar: domains, rank by size, abuse figures (free)
curl -sS "${BASE}?method=registrar-info&q=namecheap"
echo

# 9. A DNS provider: domains, market share (free)
curl -sS "${BASE}?method=dns-provider-info&q=cloudflare"
echo

# 10. Every zone with at least 5 million domains (free)
curl -sS "${BASE}?method=zones&min_domains=5000000"
echo

# 11. Domain lookup (Bearer token, a free account gets 50 lookups a day)
curl -sS -H "Authorization: Bearer ${TOKEN}" "${BASE}?method=lookup-domain&domain=example.com"
echo

# 12. Domains on an IP address (Bearer token, a free account sees the first 100 domains of an address)
curl -sS -H "Authorization: Bearer ${TOKEN}" "${BASE}?method=lookup-ip&ip=172.67.69.160&limit=5"
echo

# 13. The account behind the token, its plan and limits (Bearer token)
curl -sS -H "Authorization: Bearer ${TOKEN}" "${BASE}?method=me"
echo

# 14. A 24-hour download link for the .net domain list (Bearer token of an account with a plan)
curl -sS -H "Authorization: Bearer ${TOKEN}" "${BASE}?method=download-url&zone_tld=net&dataset_type=list"
echo

# Errors come as {"error": {"code": "...", "message": "..."}} with the matching HTTP status,
# e.g. 429 {"error": {"code": "rate_limited", ..., "retry_after": 60}} when a limit is reached.
# curl prints them like any other answer, so a step without access (wrong token, no plan) does not stop the script.
