#!/usr/bin/env node
// NetAPI JSON API (/api-json/): JSON answers for integrations and AI tools.
// Free methods need no token. The lookups and "me" need a token (a free account is enough,
// 50 lookups a day), download links need a plan. The token goes into a Bearer header.
// Node.js 18+ (global fetch), no dependencies.

const TOKEN = 'YOUR_API_TOKEN';
const BASE = 'https://netapi.com/api-json/';

async function call(method, params = {}, token = null) {
  const url = new URL(BASE);
  url.searchParams.set('method', method);
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null) url.searchParams.set(key, String(value));
  }
  const headers = { Accept: 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  const response = await fetch(url, { headers });
  const body = await response.json(); // errors are JSON too: {"error": {"code", "message"}}
  if (!response.ok) {
    if (response.status === 429) console.error(`rate limited, retry after ${body.error.retry_after} s`);
    throw new Error(`${response.status} ${body.error.code}: ${body.error.message}`);
  }
  return body;
}

// The same call for the methods that need a token: an API error (wrong token, limit reached, no plan)
// is printed and null is returned, so the script goes on.
async function callSoft(method, params = {}, token = null) {
  try {
    return await call(method, params, token);
  } catch (error) {
    console.error(`${method}: ${error.message}`);
    return null;
  }
}

(async () => {
  // 1. compromised check (free)
  const check = await call('compromised-check', { value: 'example.com' });
  console.log('example.com listed now:', check.listed_now, '| ever:', check.listed_ever);

  // 2. adult website blocklists check (free, list is "strict", "extended" or null)
  const adult = await call('adult-check', { value: 'example.com' });
  console.log('example.com on the adult blocklists:', adult.listed, '| list:', adult.list);

  // 3. newly registered domains containing "crypto" (free)
  const fresh = await call('search-new', { q: 'crypto', days: 3, limit: 5 });
  for (const row of fresh.results) console.log(row.added_on, row.domain);

  // 4. TLD statistics (free)
  const stats = await call('tld-stats', { tld: 'de' });
  console.log('.de domains:', stats.domains, '| registry:', stats.registry);

  // 5. rank of a domain in the NetAPI Top 1M (free, rank is null outside the list)
  const rank = await call('domain-rank', { domain: 'github.com' });
  console.log('github.com rank:', rank.rank, '| inside .com:', rank.rank_in_tld);

  // 6. the websites users in a country visit most (free, global_rank is null outside the Top 1M)
  const top = await call('top-websites', { country: 'de', limit: 5 });
  console.log('most visited in', top.country, '| data of', top.data_month);
  for (const row of top.results) console.log(row.rank, row.domain, '| global rank:', row.global_rank);

  // 7. a slice of the NetAPI Top 1M (free)
  const top1m = await call('top-1m', { limit: 5 });
  console.log('Top 1M starts with:', top1m.results.map((row) => row.domain));

  // 8. a registrar (free)
  const registrar = await call('registrar-info', { q: 'namecheap' });
  console.log(registrar.name, '| id:', registrar.id, '| domains:', registrar.domains, '| rank by size:', registrar.rank_by_size);

  // 9. a DNS provider (free, market_share is null when the provider is outside the market statistics)
  const provider = await call('dns-provider-info', { q: 'cloudflare' });
  console.log(provider.name, '| domains:', provider.domains, '| market share, %:', provider.market_share?.share_pct ?? null);

  // 10. every zone with at least 5 million domains (free)
  const zones = await call('zones', { min_domains: 5000000 });
  console.log(zones.count, 'of', zones.zones_total, 'zones:', zones.zones.map((zone) => zone.tld));

  // 11. domain lookup (token, a free account gets 50 lookups a day)
  const lookup = await callSoft('lookup-domain', { domain: 'example.com' }, TOKEN);
  if (lookup) console.log('nameservers:', lookup.dns, '| expires:', lookup.expires_on);

  // 12. domains on an IP address (token, a free account sees the first 100 domains of an address)
  const reverse = await callSoft('lookup-ip', { ip: '172.67.69.160', limit: 5 }, TOKEN);
  if (reverse) console.log(reverse.total, 'domains on the address, the first:', reverse.domains.map((row) => row.domain));

  // 13. the account behind the token (a limit is null when there is none)
  const me = await callSoft('me', {}, TOKEN);
  if (me) console.log('tier:', me.tier, '| lookups a day:', me.limits.lookup.per_day);

  // 14. a 24-hour download link for the .net domain list (token of an account with a plan)
  const link = await callSoft('download-url', { zone_tld: 'net', dataset_type: 'list' }, TOKEN);
  if (link) console.log(link.file_name, '|', link.size_bytes, 'bytes |', link.download_url);
})().catch((error) => {
  console.error(error.message);
  process.exit(1);
});
