<?php
/*
 * NetAPI JSON API (/api-json/): JSON answers for integrations and AI tools.
 * Free methods need no token. The lookups and "me" need a token (a free account is enough,
 * 50 lookups a day), download links need a plan. The token goes into a Bearer header.
 * PHP 8+, cURL extension.
 */

const TOKEN = 'YOUR_API_TOKEN';
const BASE = 'https://netapi.com/api-json/';

/**
 * Run one method; throws on an API error (errors are JSON too: {"error": {"code", "message"}}).
 */
function call(string $method, array $params = [], ?string $token = null): array
{
    $url = BASE . '?' . http_build_query(['method' => $method] + array_filter($params, static fn($v) => $v !== null));
    $headers = ['Accept: application/json'];
    if ($token !== null) {
        $headers[] = 'Authorization: Bearer ' . $token;
    }
    $curl = curl_init($url);
    curl_setopt_array($curl, [CURLOPT_RETURNTRANSFER => true, CURLOPT_HTTPHEADER => $headers, CURLOPT_TIMEOUT => 60]);
    $body = curl_exec($curl);
    $status = (int)curl_getinfo($curl, CURLINFO_HTTP_CODE);
    curl_close($curl);
    $data = json_decode((string)$body, true) ?? [];
    if ($status !== 200) {
        if ($status === 429) {
            fwrite(STDERR, 'rate limited, retry after ' . ($data['error']['retry_after'] ?? '?') . " s\n");
        }
        throw new RuntimeException($status . ' ' . ($data['error']['code'] ?? '') . ': ' . ($data['error']['message'] ?? $body));
    }
    return $data;
}

/**
 * The same call for the methods that need a token: an API error (wrong token, limit reached, no plan)
 * is printed and null is returned, so the script goes on.
 */
function callSoft(string $method, array $params = [], ?string $token = null): ?array
{
    try {
        return call($method, $params, $token);
    } catch (RuntimeException $e) {
        fwrite(STDERR, $method . ': ' . $e->getMessage() . "\n");
        return null;
    }
}

// 1. compromised check (free)
$check = call('compromised-check', ['value' => 'example.com']);
echo 'example.com listed now: ', var_export($check['listed_now'], true), ' | ever: ', var_export($check['listed_ever'], true), PHP_EOL;

// 2. adult website blocklists check (free, list is "strict", "extended" or null)
$adult = call('adult-check', ['value' => 'example.com']);
echo 'example.com on the adult blocklists: ', var_export($adult['listed'], true), ' | list: ', $adult['list'] ?? '-', PHP_EOL;

// 3. newly registered domains containing "crypto" (free)
$fresh = call('search-new', ['q' => 'crypto', 'days' => 3, 'limit' => 5]);
foreach ($fresh['results'] as $row) {
    echo $row['added_on'], ' ', $row['domain'], PHP_EOL;
}

// 4. TLD statistics (free)
$stats = call('tld-stats', ['tld' => 'de']);
echo '.de domains: ', $stats['domains'], ' | registry: ', $stats['registry'], PHP_EOL;

// 5. rank of a domain in the NetAPI Top 1M (free, rank is null outside the list)
$rank = call('domain-rank', ['domain' => 'github.com']);
echo 'github.com rank: ', $rank['rank'] ?? '-', ' | inside .com: ', $rank['rank_in_tld'] ?? '-', PHP_EOL;

// 6. the websites users in a country visit most (free, global_rank is null outside the Top 1M)
$top = call('top-websites', ['country' => 'de', 'limit' => 5]);
echo 'most visited in ', $top['country'], ' | data of ', $top['data_month'], PHP_EOL;
foreach ($top['results'] as $row) {
    echo $row['rank'], ' ', $row['domain'], ' | global rank: ', $row['global_rank'] ?? '-', PHP_EOL;
}

// 7. a slice of the NetAPI Top 1M (free)
$top1m = call('top-1m', ['limit' => 5]);
echo 'Top 1M starts with: ', implode(', ', array_column($top1m['results'], 'domain')), PHP_EOL;

// 8. a registrar (free)
$registrar = call('registrar-info', ['q' => 'namecheap']);
echo $registrar['name'], ' | id: ', $registrar['id'], ' | domains: ', $registrar['domains'], ' | rank by size: ', $registrar['rank_by_size'], PHP_EOL;

// 9. a DNS provider (free, market_share is null when the provider is outside the market statistics)
$provider = call('dns-provider-info', ['q' => 'cloudflare']);
echo $provider['name'], ' | domains: ', $provider['domains'], ' | market share, %: ', $provider['market_share']['share_pct'] ?? '-', PHP_EOL;

// 10. every zone with at least 5 million domains (free)
$zones = call('zones', ['min_domains' => 5000000]);
echo $zones['count'], ' of ', $zones['zones_total'], ' zones: ', implode(', ', array_column($zones['zones'], 'tld')), PHP_EOL;

// 11. domain lookup (token, a free account gets 50 lookups a day)
$lookup = callSoft('lookup-domain', ['domain' => 'example.com'], TOKEN);
if ($lookup !== null) {
    echo 'nameservers: ', implode(', ', $lookup['dns'] ?? []), ' | expires: ', $lookup['expires_on'] ?? '-', PHP_EOL;
}

// 12. domains on an IP address (token, a free account sees the first 100 domains of an address)
$reverse = callSoft('lookup-ip', ['ip' => '172.67.69.160', 'limit' => 5], TOKEN);
if ($reverse !== null) {
    echo $reverse['total'], ' domains on the address, the first: ', implode(', ', array_column($reverse['domains'], 'domain')), PHP_EOL;
}

// 13. the account behind the token (a limit is null when there is none)
$me = callSoft('me', [], TOKEN);
if ($me !== null) {
    echo 'tier: ', $me['tier'], ' | lookups a day: ', $me['limits']['lookup']['per_day'] ?? 'no limit', PHP_EOL;
}

// 14. a 24-hour download link for the .net domain list (token of an account with a plan)
$link = callSoft('download-url', ['zone_tld' => 'net', 'dataset_type' => 'list'], TOKEN);
if ($link !== null) {
    echo $link['file_name'], ' | ', $link['size_bytes'], ' bytes | ', $link['download_url'], PHP_EOL;
}
