# `zones` — list of supported domain zones

Returns every TLD available in NetAPI and whether it is a country-code TLD.

Use it to discover valid `zone_tld` values for [`download`](download.md) and [`compromised-zone`](compromised-zone.md).

- **Authentication:** none
- **Parameters:** none
- **Response:** plain CSV with a header row, about 1,600 lines

## Request

```
GET https://netapi.com/api2/?method=zones
```

## Response

```
zoneTLD,isUpdatedDaily,isCountryCode
```

| Column | Type | Description |
|---|---|---|
| `zoneTLD` | string | The top-level domain without the leading dot: `com`, `de`, `uk`. Only first-level TLDs are listed — second-level zones such as `co.uk` are part of `uk`. Internationalised TLDs are given in punycode, e.g. `xn--p1ai` for `.рф`. |
| `isUpdatedDaily` | `1` | Always `1`: every zone is updated daily. Kept so that the columns of existing clients do not shift. |
| `isCountryCode` | `0` / `1` | `1` — country-code TLD (ccTLD); `0` — generic TLD (gTLD). |

Example (the order of the lines is not significant):

```
zoneTLD,isUpdatedDaily,isCountryCode
com,1,0
org,1,0
ru,1,1
xn--p1ai,1,1
de,1,1
io,1,1
```

## Examples

cURL:

```bash
curl "https://netapi.com/api2/?method=zones"
```

Python — collect the country-code zones:

```python
import csv
import io
import requests

resp = requests.get("https://netapi.com/api2/", params={"method": "zones"}, timeout=30)
resp.raise_for_status()

country_zones = [
    row["zoneTLD"]
    for row in csv.DictReader(io.StringIO(resp.text))
    if row["isCountryCode"] == "1"
]
print(len(country_zones), "country-code zones")
```

## Notes

- Counts of registered domains per zone are not part of this response; they are shown on the zone pages, e.g. [netapi.com/com-domains/](https://netapi.com/com-domains/).
- The same list can be downloaded as a file from the [API reference](https://netapi.com/help/api/#zone-api).
