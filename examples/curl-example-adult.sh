#!/usr/bin/env sh
# Download the NetAPI blocklist of adult websites (free, no token required), e.g. for a DNS blocker or a router.
# list: strict (for blocking without a review) | extended (strict plus a broader, less certain part)
# format: plain | hosts | adblock | dnsmasq | unbound
#
# Usage: sh curl-example-adult.sh

curl --fail --silent \
  "https://netapi.com/api2/?method=adult&list=strict" \
  --output netapi-adult-strict.txt

# Number of listed domains (the first line is a "#" comment):
grep -vc '^#' netapi-adult-strict.txt

# The same list as a dnsmasq config under its fixed file name:
curl --fail --silent \
  "https://netapi.com/api2/netapi-adult-strict-dnsmasq.txt" \
  --output netapi-adult-strict-dnsmasq.conf
