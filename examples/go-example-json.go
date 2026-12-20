//go:build ignore

// NetAPI JSON API (/api-json/): JSON answers for integrations and AI tools.
// Free methods need no token. The lookups and "me" need a token (a free account is enough,
// 50 lookups a day), download links need a plan. The token goes into a Bearer header.
// Standard library only: go run go-example-json.go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

const (
	token = "YOUR_API_TOKEN"
	base  = "https://netapi.com/api-json/"
)

type apiError struct {
	Error struct {
		Code       string `json:"code"`
		Message    string `json:"message"`
		RetryAfter int    `json:"retry_after"`
	} `json:"error"`
}

// call runs one method and decodes the JSON answer into out; withToken adds the Bearer header.
func call(method string, params map[string]string, withToken bool, out any) error {
	query := url.Values{"method": {method}}
	for key, value := range params {
		query.Set(key, value)
	}
	req, err := http.NewRequest(http.MethodGet, base+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if withToken {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e apiError // errors are JSON too
		_ = json.NewDecoder(resp.Body).Decode(&e)
		if resp.StatusCode == http.StatusTooManyRequests {
			fmt.Fprintf(os.Stderr, "rate limited, retry after %d s\n", e.Error.RetryAfter)
		}
		return fmt.Errorf("%d %s: %s", resp.StatusCode, e.Error.Code, e.Error.Message)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// must stops the program when a free method fails.
func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// soft is for the methods that need a token: an API error (wrong token, limit reached, no plan)
// is printed and false is returned, so the program goes on.
func soft(method string, err error) bool {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", method, err)
		return false
	}
	return true
}

func main() {
	// 1. compromised check (free)
	var check struct {
		ListedNow  bool `json:"listed_now"`
		ListedEver bool `json:"listed_ever"`
	}
	must(call("compromised-check", map[string]string{"value": "example.com"}, false, &check))
	fmt.Println("example.com listed now:", check.ListedNow, "| ever:", check.ListedEver)

	// 2. adult website blocklists check (free, list is "strict", "extended" or null)
	var adult struct {
		Listed bool    `json:"listed"`
		List   *string `json:"list"`
	}
	must(call("adult-check", map[string]string{"value": "example.com"}, false, &adult))
	adultList := "-"
	if adult.List != nil {
		adultList = *adult.List
	}
	fmt.Println("example.com on the adult blocklists:", adult.Listed, "| list:", adultList)

	// 3. newly registered domains containing "crypto" (free)
	var fresh struct {
		Results []struct {
			Domain  string `json:"domain"`
			AddedOn string `json:"added_on"`
		} `json:"results"`
		Truncated bool `json:"truncated"`
	}
	must(call("search-new", map[string]string{"q": "crypto", "days": "3", "limit": "5"}, false, &fresh))
	for _, row := range fresh.Results {
		fmt.Println(row.AddedOn, row.Domain)
	}

	// 4. TLD statistics (free)
	var stats struct {
		Domains  int    `json:"domains"`
		Registry string `json:"registry"`
	}
	must(call("tld-stats", map[string]string{"tld": "de"}, false, &stats))
	fmt.Println(".de domains:", stats.Domains, "| registry:", stats.Registry)

	// 5. rank of a domain in the NetAPI Top 1M (free, rank is null outside the list)
	var rank struct {
		Rank      *int `json:"rank"`
		RankInTLD *int `json:"rank_in_tld"`
	}
	must(call("domain-rank", map[string]string{"domain": "github.com"}, false, &rank))
	if rank.Rank != nil && rank.RankInTLD != nil {
		fmt.Println("github.com rank:", *rank.Rank, "| inside .com:", *rank.RankInTLD)
	} else {
		fmt.Println("github.com is not in the Top 1M")
	}

	// 6. the websites users in a country visit most (free)
	var top struct {
		Results []struct {
			Rank   int    `json:"rank"`
			Domain string `json:"domain"`
		} `json:"results"`
		Country   string `json:"country"`
		DataMonth string `json:"data_month"`
	}
	must(call("top-websites", map[string]string{"country": "de", "limit": "5"}, false, &top))
	fmt.Println("most visited in", top.Country, "| data of", top.DataMonth)
	for _, row := range top.Results {
		fmt.Println(row.Rank, row.Domain)
	}

	// 7. a slice of the NetAPI Top 1M (free)
	var top1m struct {
		Results []struct {
			Rank   int    `json:"rank"`
			Domain string `json:"domain"`
		} `json:"results"`
	}
	must(call("top-1m", map[string]string{"limit": "5"}, false, &top1m))
	for _, row := range top1m.Results {
		fmt.Println(row.Rank, row.Domain)
	}

	// 8. a registrar (free)
	var registrar struct {
		ID         int    `json:"id"`
		Name       string `json:"name"`
		Domains    int    `json:"domains"`
		RankBySize int    `json:"rank_by_size"`
	}
	must(call("registrar-info", map[string]string{"q": "namecheap"}, false, &registrar))
	fmt.Println(registrar.Name, "| id:", registrar.ID, "| domains:", registrar.Domains, "| rank by size:", registrar.RankBySize)

	// 9. a DNS provider (free, market_share is null when the provider is outside the market statistics)
	var provider struct {
		MarketShare *struct {
			SharePct float64 `json:"share_pct"`
		} `json:"market_share"`
		Name    string `json:"name"`
		Domains int    `json:"domains"`
	}
	must(call("dns-provider-info", map[string]string{"q": "cloudflare"}, false, &provider))
	fmt.Println(provider.Name, "| domains:", provider.Domains)
	if provider.MarketShare != nil {
		fmt.Println("market share, %:", provider.MarketShare.SharePct)
	}

	// 10. every zone with at least 5 million domains (free)
	var zones struct {
		Zones []struct {
			TLD     string `json:"tld"`
			Domains int    `json:"domains"`
		} `json:"zones"`
		ZonesTotal int `json:"zones_total"`
		Count      int `json:"count"`
	}
	must(call("zones", map[string]string{"min_domains": "5000000"}, false, &zones))
	fmt.Println(zones.Count, "of", zones.ZonesTotal, "zones have 5 million domains or more:")
	for _, zone := range zones.Zones {
		fmt.Println(zone.TLD, zone.Domains)
	}

	// 11. domain lookup (token, a free account gets 50 lookups a day)
	var lookup struct {
		DNS       []string `json:"dns"`
		ExpiresOn string   `json:"expires_on"`
	}
	if soft("lookup-domain", call("lookup-domain", map[string]string{"domain": "example.com"}, true, &lookup)) {
		fmt.Println("nameservers:", lookup.DNS, "| expires:", lookup.ExpiresOn)
	}

	// 12. domains on an IP address (token, a free account sees the first 100 domains of an address)
	var reverse struct {
		Domains []struct {
			Domain string `json:"domain"`
		} `json:"domains"`
		Total int `json:"total"`
	}
	if soft("lookup-ip", call("lookup-ip", map[string]string{"ip": "172.67.69.160", "limit": "5"}, true, &reverse)) {
		fmt.Println(reverse.Total, "domains on the address, the first:")
		for _, row := range reverse.Domains {
			fmt.Println(row.Domain)
		}
	}

	// 13. the account behind the token (a limit is null when there is none)
	var me struct {
		Limits map[string]struct {
			PerMinute *int `json:"per_minute"`
			PerDay    *int `json:"per_day"`
		} `json:"limits"`
		Tier string `json:"tier"`
	}
	if soft("me", call("me", nil, true, &me)) {
		fmt.Println("tier:", me.Tier)
		if perDay := me.Limits["lookup"].PerDay; perDay != nil {
			fmt.Println("lookups a day:", *perDay)
		}
	}

	// 14. a 24-hour download link for the .net domain list (token of an account with a plan)
	var link struct {
		DownloadURL string `json:"download_url"`
		FileName    string `json:"file_name"`
		SizeBytes   int64  `json:"size_bytes"`
	}
	if soft("download-url", call("download-url", map[string]string{"zone_tld": "net", "dataset_type": "list"}, true, &link)) {
		fmt.Println(link.FileName, "|", link.SizeBytes, "bytes |", link.DownloadURL)
	}
}
