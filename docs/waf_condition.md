# WAF condition

## List
The listing operation returns a list of WAF conditions.

### Example
```go
rules, err := api.ListWAFConditionsContext(ctx)
if err != nil {
    log.Fatal(err)
}
```

## Matching types
`ListWAFConditionMatchingTypesContext` returns the matching types a condition accepts. The outer key of the result is the name of a condition, the inner map holds each matching type with its display label. A condition without an entry of its own uses the types under `WAFConditionMatchingTypesDefault` (`default`).

The condition `http_status` is the exception. It has no entry of its own, but the API only accepts the regular expression types for it: `REGEX`, `IREGEX`, `NOT REGEX` and `NOT IREGEX`. It refuses the other types listed under `default`.

### Example
```go
matchingTypes, err := api.ListWAFConditionMatchingTypesContext(ctx)
if err != nil {
    log.Fatal(err)
}

// Not for the condition "http_status", see above.
types, ok := matchingTypes[condition.Name]
if !ok {
    types = matchingTypes[myrasec.WAFConditionMatchingTypesDefault]
}
```

| Key | Matching types |
|---|---|
| `default` | `REGEX`, `IREGEX`, `NOT REGEX`, `NOT IREGEX`, `EXACT`, `PREFIX`, `SUFFIX`, `NOT EXACT`, `NOT PREFIX`, `NOT SUFFIX` (for `http_status` only the first four) |
| `score` | `GREATER_THAN`, `LESS_THAN`, `EQUALS` |
| `country` | `EQUALS`, `NOT_EQUALS` |
| `continent` | `EQUALS`, `NOT_EQUALS` |

The table lists the values at the time of writing. The result of the function is the reference. A Go map has no order, so sort the types before showing them.

## Countries
`ListWAFCountriesContext` returns the countries the conditions `country` and `continent` can match. The API returns all of them in one answer, without paging.

```go
type WAFCountry struct {
    ID            int    `json:"id"`
    CountryCode   string `json:"countryCode"`
    Country       string `json:"country"`
    ContinentCode string `json:"continentCode"`
    Continent     string `json:"continent"`
}
```

| Field | Type | Description|
|---|---|---|
| `ID` | int | The unique identifier of the country. |
| `CountryCode` | string | The two-letter code of the country, for example `DE`. |
| `Country` | string | The display name of the country. |
| `ContinentCode` | string | The two-letter code of the continent the country belongs to, for example `EU`. |
| `Continent` | string | The display name of the continent. |

The condition `country` takes a comma separated list of `CountryCode` values as value, the condition `continent` a comma separated list of `ContinentCode` values.

### Example
```go
countries, err := api.ListWAFCountriesContext(ctx)
if err != nil {
    log.Fatal(err)
}
```

## Condition types
| Condition display name | Name | Description | Phase (Request/in or Response/out) | Key-Value pair |
| - | - | - | - | - |
| Custom header | custom_header | The "Custom header" condition allows you to specify a freely definable key value pair for a header for matching. | in/out | Yes |
| Host header | host | You can match to a specific value within the host header. | in | Only value |
| User-Agent header | user_agent | Here you can match to the content of the User-Agent header. | in | Only value |
| Accept header | accept | The "Accept header" condition allows you to match to the requested Content-Type header (MIME type). | in | Only value |
| Accept-Encoding header | accept_encoding | The "Accept-Encoding header" condition allows you to match to the requested compression method. | in | Only value |
| Cookie | cookie | You can specify a freely definable key value pair for a cookie for matching. | in | Yes |
| Path | url | Here you can match a freely definable path. | in | Only value |
| Request method | method | The "Request method" condition allows you to match to the HTTP method used. | in | Only value |
| Query string argument | arg | The "Query string argument" condition allows you to specify a freely definable key value pair for matching. | in | Yes |
| Post argument | postarg | The "Post argument" condition allows you to match to a key value pair of a POST. | in | Yes |
| Query string | querystring | Here you can match to freely definable query strings. | in | Only value |
| Fingerprint | fingerprint | The "Fingerprint" condition allows you to define geo-blocking, AS blocking (Autonomous System), or Managed Myra fingerprint blocking. | in/out | Only value |
| Remote IP address | remote_addr | The "Remote IP address" condition allows you to match to the client IP address. This works with both IPv4 and IPv6 addresses. | in | Only value |
| Score | score | The "Score" condition allows you to match to points assigned by the scoring rules. | in | Only value |
| Set-Cookie header | set_cookie | The "Set-Cookie header" is used by web servers to send cookies to the browser by Nginx. | out | Only value |
| Content-Type header | content_type | The "Content-Type header" is used to filter the content allowed to access the website. | out | Only value |
