# Statistics reports

The statistics reports are ready-made evaluations of the requests and the traffic of a time range: totals, the course over time, the HTTP status codes, the most requested URLs and the countries the requests came from. They are read-only.

For an evaluation with data sources of your own choice see [Statistics](./statistics.md).

| Report | Function | Covers |
|---|---|---|
| Totals | `GetStatisticsTotalsContext` | every subdomain the user may read or what a filter names |
| Traffic | `GetStatisticsTrafficContext` | every subdomain the user may read |
| HTTP status codes | `ListStatisticsStatusCodesContext` | a filter |
| Top URLs | `ListStatisticsTopURLsContext` | a filter |
| Cached URLs | `ListStatisticsCachedURLsContext` | a filter |
| Countries | `ListStatisticsCountriesContext` | a filter |
| Histogram | `GetStatisticsHistogramContext` | a filter |

## Time range
Every report takes the start and the end of its time range as `time.Time`. The SDK sends them as Unix timestamps in seconds.

- The start has to be at least one second before the end.
- The start must not lie in the future. The API answers such a range with status 400.
- The API reads timestamps with ten digits only, so both times have to lie between `2001-09-09T01:46:40Z` and `2286-11-20T17:46:39Z`. The SDK checks this and the order of the two times before it sends the request and returns an error.

## Filter
```go
type StatisticsFilter struct {
    Domains    []string `json:"domains,omitempty"`
    SubDomains []string `json:"subDomains,omitempty"`
}
```

| Field | Type | Description|
|---|---|---|
| `Domains` | []string | Names of domains. Each one stands for all subdomains of the domain. |
| `SubDomains` | []string | Fully qualified names of subdomains. |

A filter needs at least one entry in `Domains` or `SubDomains`. The SDK returns an error for an empty filter without asking the API.

The API answers a filter with a name it does not know with status 400. It leaves out the domains and subdomains the user may not read and the domains that are not verified yet, without an error: the report then covers the rest of the filter. When nothing is left, the API answers with status 403. The SDK returns both as `*APIError`, see [Errors](#errors).

## Graphs
The course of a figure over time is a `StatisticsGraph`.

```go
type StatisticsGraph struct {
    Sum    int64                  `json:"sum,omitempty"`
    Points []StatisticsGraphPoint `json:"data"`
}

type StatisticsGraphPoint struct {
    X float64 `json:"x"`
    Y float64 `json:"y"`
}
```

| Field | Type | Description|
|---|---|---|
| `Sum` | int64 | The sum of the values of the whole time range. The API fills it in the traffic report only, it is 0 in all other reports. |
| `Points` | []StatisticsGraphPoint | The data points in the order of their time. |
| `X` | float64 | The time of the data point as a Unix timestamp in milliseconds. `Time()` returns it as `time.Time`. |
| `Y` | float64 | The value at that time. |

The points are meant for drawing a curve:

- A period without a value can be missing from the points.
- For a time range of more than one day the API can thin out the points. It then returns a selection of them that keeps the shape of the curve and its highest value.

So do not rely on a fixed distance between two points and do not add up the points to get a total. Read totals from `Data` of the [totals](#totals) or from `Sum`.

## Totals
The totals of the requests and the traffic of a time range and their course over time.

```go
type StatisticsTotals struct {
    Graph StatisticsTotalsGraph `json:"graph"`
    Data  StatisticsTotalsData  `json:"data"`
}
```

| Field | Type | Description|
|---|---|---|
| `Graph` | StatisticsTotalsGraph | The course over time, one `StatisticsGraph` per figure: `TotalRequests`, `TotalCachedRequests`, `TotalUncachedRequests`, `TotalBlockedRequests`, `TotalRedirectRequests`, `TotalVerifiedRequests`, `TotalIngressTraffic` and `TotalEgressTraffic`. |
| `Data` | StatisticsTotalsData | The totals of the time range, see below. |

`StatisticsTotalsData` holds these figures:

| Field | Type | Description|
|---|---|---|
| `TotalRequests` | int64 | All requests. |
| `TotalHTTPSRequests` | int64 | Requests over HTTPS. |
| `TotalNonHTTPSRequests` | int64 | Requests over plain HTTP. |
| `TotalBlockedRequests` | int64 | Blocked requests. |
| `TotalCachedRequests` | int64 | Requests answered from the cache. |
| `TotalUncachedRequests` | int64 | Requests passed to the origin. |
| `TotalRedirectRequests` | int64 | Requests answered with a redirect by Myra. |
| `TotalVerifiedRequests` | int64 | Requests that had to pass a verification. |
| `TotalTraffic` | int64 | All traffic in bytes. |
| `TotalIngressTraffic` | int64 | Incoming traffic in bytes. |
| `TotalEgressTraffic` | int64 | Outgoing traffic in bytes. |
| `TotalCachedTraffic` | int64 | Traffic delivered from the cache in bytes. |
| `TotalUncachedTraffic` | int64 | Traffic delivered from the origin in bytes. |
| `TotalOtherTraffic` | int64 | Outgoing traffic that is neither cached nor uncached traffic, in bytes. |
| `MeanRequestsPS` | float64 | Requests per second. |
| `MeanBlockedRequestsPS` | float64 | Blocked requests per second. |
| `MeanCachedRequestsPS` | float64 | Cached requests per second. |
| `MeanUncachedRequestsPS` | float64 | Uncached requests per second. |
| `MeanRedirectRequestsPS` | float64 | Redirected requests per second. |
| `MeanVerifiedRequestsPS` | float64 | Verified requests per second. |
| `MeanTrafficPS` | float64 | Bytes per second. |
| `MeanCachedTrafficPS` | float64 | Cached bytes per second. |
| `MeanUncachedTrafficPS` | float64 | Uncached bytes per second. |
| `UpstreamTimeAvg` | float64 | The average response time of the origin in milliseconds. |

### Example
```go
end := time.Now()
start := end.Add(-24 * time.Hour)

// Every subdomain the user may read.
totals, err := api.GetStatisticsTotalsContext(ctx, start, end, nil)
if err != nil {
    log.Fatal(err)
}

log.Printf("%d requests, %d of them blocked", totals.Data.TotalRequests, totals.Data.TotalBlockedRequests)

// One domain with all its subdomains.
totals, err = api.GetStatisticsTotalsContext(ctx, start, end, &myrasec.StatisticsFilter{
    Domains: []string{"example.com"},
})
if err != nil {
    log.Fatal(err)
}

for _, point := range totals.Graph.TotalRequests.Points {
    log.Printf("%s: %.0f", point.Time().Format(time.RFC3339), point.Y)
}
```

Without a filter (`nil`) the report covers every subdomain the user may read. When the user may read none, the report is empty: all figures are 0 and the graphs have no points.

## Traffic
The traffic of a time range in bytes, over every subdomain the user may read. This report takes no filter.

```go
type StatisticsTraffic struct {
    TotalTraffic         StatisticsGraph `json:"total_traffic"`
    TotalCachedTraffic   StatisticsGraph `json:"total_cached_traffic"`
    TotalUncachedTraffic StatisticsGraph `json:"total_uncached_traffic"`
}
```

| Field | Type | Description|
|---|---|---|
| `TotalTraffic` | StatisticsGraph | All traffic in bytes. |
| `TotalCachedTraffic` | StatisticsGraph | Traffic delivered from the cache in bytes. |
| `TotalUncachedTraffic` | StatisticsGraph | Traffic delivered from the origin in bytes. |

Each of the three graphs carries its `Sum`.

### Example
```go
traffic, err := api.GetStatisticsTrafficContext(ctx, start, end)
if err != nil {
    log.Fatal(err)
}

log.Printf("%d bytes, %d of them from the cache", traffic.TotalTraffic.Sum, traffic.TotalCachedTraffic.Sum)
```

When the user may read no subdomain, the report is empty.

## HTTP status codes
The number of requests per HTTP status code.

```go
type StatisticsStatusCode struct {
    StatusCode int     `json:"status_code"`
    Value      float64 `json:"value"`
}
```

| Field | Type | Description|
|---|---|---|
| `StatusCode` | int | The HTTP status code. |
| `Value` | float64 | The number of requests answered with this status code. |

The API counts a fixed set of status codes. The list holds every one of them, also those without a request (`Value` is 0), ordered by `Value` with the highest first. A status code outside of this set is not reported.

### Example
```go
codes, err := api.ListStatisticsStatusCodesContext(ctx, start, end, &myrasec.StatisticsFilter{
    SubDomains: []string{"www.example.com"},
})
if err != nil {
    log.Fatal(err)
}

for _, code := range codes {
    log.Printf("%d: %.0f", code.StatusCode, code.Value)
}
```

## Top URLs and cached URLs
Two lists of URLs with up to ten entries each:

- `ListStatisticsTopURLsContext` returns the URLs the origin delivered the most traffic for, ordered by `Cost`.
- `ListStatisticsCachedURLsContext` returns the URLs that were answered from the cache most often, ordered by `Count`.

```go
type StatisticsURL struct {
    URL   string `json:"url"`
    Count int64  `json:"count"`
    Cost  int64  `json:"cost,omitempty"`
}
```

| Field | Type | Description|
|---|---|---|
| `URL` | string | The requested path, without the name of the subdomain. |
| `Count` | int64 | The number of requests the API reports for the URL. The list of the cached URLs is ordered by it. |
| `Cost` | int64 | The traffic the API reports as delivered by the origin for the URL, in bytes. The list of the top URLs is ordered by it. It is 0 when the API reports none, as in the list of the cached URLs. |

Read `Count` and `Cost` as weights for the order of a list. They do not have to be the totals of the time range, so do not compare them with the figures of the [totals](#totals).

### Example
```go
filter := &myrasec.StatisticsFilter{SubDomains: []string{"www.example.com"}}

urls, err := api.ListStatisticsTopURLsContext(ctx, start, end, filter)
if err != nil {
    log.Fatal(err)
}

for _, entry := range urls {
    log.Printf("%s: %d requests, %d bytes", entry.URL, entry.Count, entry.Cost)
}

cached, err := api.ListStatisticsCachedURLsContext(ctx, start, end, filter)
if err != nil {
    log.Fatal(err)
}
```

An entry carries the path only. With a filter that covers more than one subdomain, equal paths of different subdomains are one entry. Pass a filter with a single subdomain to get the URLs of one host.

## Countries
The requests and the traffic per country.

```go
type StatisticsCountry struct {
    CountryCode           string             `json:"country_code"`
    TotalRequests         int64              `json:"total_requests"`
    TotalCachedRequests   int64              `json:"total_cached_requests"`
    TotalUncachedRequests int64              `json:"total_uncached_requests"`
    TotalBlockedRequests  int64              `json:"total_blocked_requests"`
    TotalRedirectRequests int64              `json:"total_redirect_requests"`
    TotalVerifiedRequests int64              `json:"total_verified_requests"`
    TotalTraffic          int64              `json:"total_traffic"`
    TotalCachedTraffic    int64              `json:"total_cached_traffic"`
    TotalUncachedTraffic  int64              `json:"total_uncached_traffic"`
    ASTypes               []StatisticsASType `json:"astype"`
}

type StatisticsASType struct {
    ASType                string `json:"astype"`
    TotalRequests         int64  `json:"total_requests"`
    TotalCachedRequests   int64  `json:"total_cached_requests"`
    TotalUncachedRequests int64  `json:"total_uncached_requests"`
    TotalTraffic          int64  `json:"total_traffic"`
    TotalCachedTraffic    int64  `json:"total_cached_traffic"`
    TotalUncachedTraffic  int64  `json:"total_uncached_traffic"`
}
```

| Field | Type | Description|
|---|---|---|
| `CountryCode` | string | The code of the country, for example `DE`. |
| `ASTypes` | []StatisticsASType | The figures of the country by the type of the network the requests came from. `ASType` names the type, as the API names it. |

The other fields are the figures of [Totals](#totals) for the country: requests are counts, traffic is in bytes.

### Example
```go
countries, err := api.ListStatisticsCountriesContext(ctx, start, end,
    myrasec.StatisticsCountrySortBlockedRequests, myrasec.StatisticsSortDescending,
    &myrasec.StatisticsFilter{Domains: []string{"example.com"}},
)
if err != nil {
    log.Fatal(err)
}

for _, country := range countries {
    log.Printf("%s: %d requests, %d blocked", country.CountryCode, country.TotalRequests, country.TotalBlockedRequests)
}
```

| parameter | values | default |
|---|---|---|
| `sortBy` | `total_requests`, `total_cached_requests`, `total_uncached_requests`, `total_blocked_requests` or `total_redirect_requests` (constants `StatisticsCountrySortRequests` to `StatisticsCountrySortRedirectRequests`) | `total_requests` |
| `direction` | `asc` or `desc` (constants `StatisticsSortAscending` and `StatisticsSortDescending`) | `desc` |

An empty value selects the default. The API answers any other value with status 403, see [Errors](#errors).

## Histogram
The course of one figure over time, as one graph per group.

```go
type StatisticsHistogram struct {
    Groups map[string]StatisticsHistogramGroup `json:"group"`
}

type StatisticsHistogramGroup struct {
    Graph StatisticsGraph `json:"graphData"`
}
```

| Field | Type | Description|
|---|---|---|
| `Groups` | map[string]StatisticsHistogramGroup | One entry per group. The key names the group as the API names it, see the list of the charts. |
| `Graph` | StatisticsGraph | The data points of the group. |

### Example
```go
histogram, err := api.GetStatisticsHistogramContext(ctx, start, end,
    myrasec.StatisticsChartRequests, myrasec.StatisticsIntervalHourly, false,
    &myrasec.StatisticsFilter{Domains: []string{"example.com"}},
)
if err != nil {
    log.Fatal(err)
}

for name, group := range histogram.Groups {
    log.Printf("%s: %d data points", name, len(group.Graph.Points))
}
```

| parameter | description | default |
|---|---|---|
| `chart` | The figure, see the list below. Required | |
| `interval` | The period of one data point: `2m`, `hourly`, `daily` or `weekly` (constants `StatisticsIntervalTwoMinutes`, `StatisticsIntervalHourly`, `StatisticsIntervalDaily` and `StatisticsIntervalWeekly`) | `hourly` |
| `compressed` | With `false` the answer has a data point for every period, also for those with the value 0. With `true` the API leaves out the data points with the value 0, apart from one next to each gap and at the start and the end of the time range. Only then it can thin out the points as described under [Graphs](#graphs) | |

The API answers a chart or an interval it does not know with status 403, see [Errors](#errors).

| chart | constant | groups |
|---|---|---|
| `total-requests` | `StatisticsChartRequests` | subdomains |
| `total-requests-without-blocked-requests` | `StatisticsChartRequestsWithoutBlocked` | subdomains |
| `total-cached-requests` | `StatisticsChartCachedRequests` | subdomains |
| `total-uncached-requests` | `StatisticsChartUncachedRequests` | subdomains |
| `total-traffic` | `StatisticsChartTraffic` | subdomains |
| `total-cached-traffic` | `StatisticsChartCachedTraffic` | subdomains |
| `total-uncached-traffic` | `StatisticsChartUncachedTraffic` | subdomains |
| `total-ingress-traffic` | `StatisticsChartIngressTraffic` | subdomains |
| `total-egress-traffic` | `StatisticsChartEgressTraffic` | subdomains |
| `upstream-time-avg` | `StatisticsChartUpstreamTime` | subdomains |
| `cached-uncached-requests-ratio` | `StatisticsChartRequestsCacheRatio` | subdomains |
| `cached-uncached-traffic-ratio` | `StatisticsChartTrafficCacheRatio` | subdomains |
| `blocked-requests-by-treatment-type` | `StatisticsChartBlockedByTreatment` | treatment types |
| `requests-by-as-type` | `StatisticsChartRequestsByASType` | types of the network |
| `requests-by-status-code` | `StatisticsChartRequestsByStatusCode` | HTTP status codes in the form `TYPE_<code>`, for example `TYPE_404` |

Every subdomain of the filter has a group in every chart. In the last three charts these groups come on top of the groups of the chart and carry no values. A group without values has no points (`Points` is `nil`). In a compressed histogram it has two points with the value 0, at the start and the end of the time range.

So do not rely on a fixed set of keys: read the groups you expect and skip the others.

## Errors
The API answers a request it refuses with an error status, which the SDK returns as `*APIError`:

```go
var apiErr *myrasec.APIError
if errors.As(err, &apiErr) {
    log.Printf("status %d", apiErr.StatusCode)

    for _, violation := range apiErr.Violations {
        log.Printf("%s", violation.Message)
    }
}
```

| status | reason |
|---|---|
| 400 | A time range the API refuses or a filter with a name the API does not know. Also a report the API could not build. |
| 403 without a violation | Nothing of the filter is left: the user may read none of it or its domains are not verified yet. |
| 403 with a violation | A sort value, a chart or an interval the API does not know. The violation says that the entity does not exist. |

The two cases of status 403 differ in `apiErr.Violations` only, which is empty in the first one.

When the API cannot build a report, it answers with the violation `Too many data points. Shorten the time period or increase the time interval.` whatever the cause was. A shorter time range or a longer interval helps when the cause was the number of data points. When the same request keeps failing with a short time range, the cause is another one.

## Caching
With caching enabled the SDK stores the answers of `GET` requests only. That covers the traffic report and the totals without a filter. Every report with a filter is sent with `POST`: it is never answered from the cache and, like every other request that is not a `GET`, it clears the cache of the SDK.
