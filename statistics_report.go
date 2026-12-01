package myrasec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Values of the sortBy parameter of ListStatisticsCountriesContext.
const (
	StatisticsCountrySortRequests         = "total_requests"
	StatisticsCountrySortCachedRequests   = "total_cached_requests"
	StatisticsCountrySortUncachedRequests = "total_uncached_requests"
	StatisticsCountrySortBlockedRequests  = "total_blocked_requests"
	StatisticsCountrySortRedirectRequests = "total_redirect_requests"
)

// Values of the direction parameter of ListStatisticsCountriesContext.
const (
	StatisticsSortAscending  = "asc"
	StatisticsSortDescending = "desc"
)

// Values of the chart parameter of GetStatisticsHistogramContext.
const (
	StatisticsChartRequests               = "total-requests"
	StatisticsChartRequestsWithoutBlocked = "total-requests-without-blocked-requests"
	StatisticsChartCachedRequests         = "total-cached-requests"
	StatisticsChartUncachedRequests       = "total-uncached-requests"
	StatisticsChartTraffic                = "total-traffic"
	StatisticsChartCachedTraffic          = "total-cached-traffic"
	StatisticsChartUncachedTraffic        = "total-uncached-traffic"
	StatisticsChartIngressTraffic         = "total-ingress-traffic"
	StatisticsChartEgressTraffic          = "total-egress-traffic"
	StatisticsChartUpstreamTime           = "upstream-time-avg"
	StatisticsChartRequestsCacheRatio     = "cached-uncached-requests-ratio"
	StatisticsChartTrafficCacheRatio      = "cached-uncached-traffic-ratio"
	StatisticsChartBlockedByTreatment     = "blocked-requests-by-treatment-type"
	StatisticsChartRequestsByASType       = "requests-by-as-type"
	StatisticsChartRequestsByStatusCode   = "requests-by-status-code"
)

// Values of the interval parameter of GetStatisticsHistogramContext.
const (
	StatisticsIntervalTwoMinutes = "2m"
	StatisticsIntervalHourly     = "hourly"
	StatisticsIntervalDaily      = "daily"
	StatisticsIntervalWeekly     = "weekly"
)

// StatisticsFilter names what a statistics report covers. At least one domain or subdomain is
// required. A domain stands for all of its subdomains.
type StatisticsFilter struct {
	// Domains holds the names of domains. Each one adds all subdomains of the domain.
	Domains []string `json:"domains,omitempty" jsonschema:"Names of domains, each one covers all subdomains of the domain. At least one entry in domains or subDomains is required."`
	// SubDomains holds the fully qualified names of subdomains.
	SubDomains []string `json:"subDomains,omitempty" jsonschema:"Fully qualified names of subdomains. At least one entry in domains or subDomains is required."`
}

// StatisticsGraphPoint is one data point of a StatisticsGraph.
type StatisticsGraphPoint struct {
	// X is the time of the data point as a Unix timestamp in milliseconds.
	X float64 `json:"x" jsonschema:"The time of the data point as a Unix timestamp in milliseconds."`
	// Y is the value at that time.
	Y float64 `json:"y" jsonschema:"The value at that time."`
}

// Time returns X as a time.
func (p StatisticsGraphPoint) Time() time.Time {
	return time.UnixMilli(int64(p.X))
}

// StatisticsGraph is a series of data points over time.
type StatisticsGraph struct {
	// Sum is the sum of the values of the whole time range. The API fills it in the traffic
	// report only (GetStatisticsTrafficContext), it is 0 in all other reports.
	Sum int64 `json:"sum,omitempty" jsonschema:"The sum of the values of the whole time range. Only filled in the traffic report."`
	// Points holds the data points in the order of their time.
	Points []StatisticsGraphPoint `json:"data" jsonschema:"The data points in the order of their time."`
}

// StatisticsTotals is the report of the requests and the traffic of a time range: the totals
// in Data and their course over time in Graph.
type StatisticsTotals struct {
	// Graph holds the course over time.
	Graph StatisticsTotalsGraph `json:"graph" jsonschema:"The course over time."`
	// Data holds the totals of the time range.
	Data StatisticsTotalsData `json:"data" jsonschema:"The totals of the time range."`
}

// StatisticsTotalsGraph holds the series of a StatisticsTotals report.
type StatisticsTotalsGraph struct {
	TotalRequests         StatisticsGraph `json:"total_requests" jsonschema:"All requests."`
	TotalCachedRequests   StatisticsGraph `json:"total_cached_requests" jsonschema:"Requests answered from the cache."`
	TotalUncachedRequests StatisticsGraph `json:"total_uncached_requests" jsonschema:"Requests passed to the origin."`
	TotalBlockedRequests  StatisticsGraph `json:"total_blocked_requests" jsonschema:"Blocked requests."`
	TotalRedirectRequests StatisticsGraph `json:"total_redirect_requests" jsonschema:"Requests answered with a redirect by Myra."`
	TotalVerifiedRequests StatisticsGraph `json:"total_verified_requests" jsonschema:"Requests that had to pass a verification."`
	TotalIngressTraffic   StatisticsGraph `json:"total_ingress_traffic" jsonschema:"Incoming traffic in bytes."`
	TotalEgressTraffic    StatisticsGraph `json:"total_egress_traffic" jsonschema:"Outgoing traffic in bytes."`
}

// StatisticsTotalsData holds the totals of a StatisticsTotals report. Requests are counts,
// traffic is in bytes, the Mean values are per second over the time range.
type StatisticsTotalsData struct {
	TotalRequests         int64 `json:"total_requests" jsonschema:"All requests."`
	TotalHTTPSRequests    int64 `json:"total_https_requests" jsonschema:"Requests over HTTPS."`
	TotalNonHTTPSRequests int64 `json:"total_non_https_requests" jsonschema:"Requests over plain HTTP."`
	TotalBlockedRequests  int64 `json:"total_blocked_requests" jsonschema:"Blocked requests."`
	TotalCachedRequests   int64 `json:"total_cached_requests" jsonschema:"Requests answered from the cache."`
	TotalUncachedRequests int64 `json:"total_uncached_requests" jsonschema:"Requests passed to the origin."`
	TotalRedirectRequests int64 `json:"total_redirect_requests" jsonschema:"Requests answered with a redirect by Myra."`
	TotalVerifiedRequests int64 `json:"total_verified_requests" jsonschema:"Requests that had to pass a verification."`
	TotalTraffic          int64 `json:"total_traffic" jsonschema:"All traffic in bytes."`
	TotalIngressTraffic   int64 `json:"total_ingress_traffic" jsonschema:"Incoming traffic in bytes."`
	TotalEgressTraffic    int64 `json:"total_egress_traffic" jsonschema:"Outgoing traffic in bytes."`
	TotalCachedTraffic    int64 `json:"total_cached_traffic" jsonschema:"Traffic delivered from the cache in bytes."`
	TotalUncachedTraffic  int64 `json:"total_uncached_traffic" jsonschema:"Traffic delivered from the origin in bytes."`
	TotalOtherTraffic     int64 `json:"total_other_traffic" jsonschema:"Outgoing traffic that is neither cached nor uncached traffic, in bytes."`

	MeanRequestsPS         float64 `json:"mean_requests_ps" jsonschema:"Requests per second."`
	MeanBlockedRequestsPS  float64 `json:"mean_blocked_requests_ps" jsonschema:"Blocked requests per second."`
	MeanCachedRequestsPS   float64 `json:"mean_cached_requests_ps" jsonschema:"Cached requests per second."`
	MeanUncachedRequestsPS float64 `json:"mean_uncached_requests_ps" jsonschema:"Uncached requests per second."`
	MeanRedirectRequestsPS float64 `json:"mean_redirect_requests_ps" jsonschema:"Redirected requests per second."`
	MeanVerifiedRequestsPS float64 `json:"mean_verified_requests_ps" jsonschema:"Verified requests per second."`
	MeanTrafficPS          float64 `json:"mean_traffic_ps" jsonschema:"Bytes per second."`
	MeanCachedTrafficPS    float64 `json:"mean_cached_traffic_ps" jsonschema:"Cached bytes per second."`
	MeanUncachedTrafficPS  float64 `json:"mean_uncached_traffic_ps" jsonschema:"Uncached bytes per second."`

	// UpstreamTimeAvg is the average response time of the origin in milliseconds.
	UpstreamTimeAvg float64 `json:"upstream_time_avg" jsonschema:"The average response time of the origin in milliseconds."`
}

// StatisticsTraffic is the report of the traffic of a time range in bytes. Each series
// carries its sum.
type StatisticsTraffic struct {
	TotalTraffic         StatisticsGraph `json:"total_traffic" jsonschema:"All traffic in bytes."`
	TotalCachedTraffic   StatisticsGraph `json:"total_cached_traffic" jsonschema:"Traffic delivered from the cache in bytes."`
	TotalUncachedTraffic StatisticsGraph `json:"total_uncached_traffic" jsonschema:"Traffic delivered from the origin in bytes."`
}

// StatisticsStatusCode is the number of requests answered with one HTTP status code.
type StatisticsStatusCode struct {
	// StatusCode is the HTTP status code.
	StatusCode int `json:"status_code" jsonschema:"The HTTP status code."`
	// Value is the number of requests answered with this status code.
	Value float64 `json:"value" jsonschema:"The number of requests answered with this status code."`
}

// StatisticsURL is one entry of a list of URLs. Count and Cost are weights for the order of
// the list: they do not have to be the totals of the time range.
type StatisticsURL struct {
	// URL is the requested path, without the name of the subdomain. With a filter that
	// covers more than one subdomain, equal paths of different subdomains are one entry.
	URL string `json:"url" jsonschema:"The requested path, without the name of the subdomain."`
	// Count is the number of requests the API reports for the URL. The list of the cached
	// URLs is ordered by it.
	Count int64 `json:"count" jsonschema:"The number of requests the API reports for the URL. It does not have to be the total of the time range."`
	// Cost is the traffic the API reports as delivered by the origin for the URL, in bytes.
	// The list of the top URLs is ordered by it. It is 0 when the API reports none, as in
	// the list of the cached URLs.
	Cost int64 `json:"cost,omitempty" jsonschema:"The traffic the API reports as delivered by the origin for the URL, in bytes. It does not have to be the total of the time range. 0 in the list of the cached URLs."`
}

// StatisticsCountry holds the requests and the traffic that came from one country.
type StatisticsCountry struct {
	// CountryCode is the code of the country, for example "DE".
	CountryCode           string `json:"country_code" jsonschema:"The code of the country, for example DE."`
	TotalRequests         int64  `json:"total_requests" jsonschema:"All requests."`
	TotalCachedRequests   int64  `json:"total_cached_requests" jsonschema:"Requests answered from the cache."`
	TotalUncachedRequests int64  `json:"total_uncached_requests" jsonschema:"Requests passed to the origin."`
	TotalBlockedRequests  int64  `json:"total_blocked_requests" jsonschema:"Blocked requests."`
	TotalRedirectRequests int64  `json:"total_redirect_requests" jsonschema:"Requests answered with a redirect by Myra."`
	TotalVerifiedRequests int64  `json:"total_verified_requests" jsonschema:"Requests that had to pass a verification."`
	TotalTraffic          int64  `json:"total_traffic" jsonschema:"All traffic in bytes."`
	TotalCachedTraffic    int64  `json:"total_cached_traffic" jsonschema:"Traffic delivered from the cache in bytes."`
	TotalUncachedTraffic  int64  `json:"total_uncached_traffic" jsonschema:"Traffic delivered from the origin in bytes."`
	// ASTypes splits the figures of the country by the type of the network the requests came from.
	ASTypes []StatisticsASType `json:"astype" jsonschema:"The figures of the country by the type of the network the requests came from."`
}

// StatisticsASType holds the requests and the traffic of one country that came from networks
// of one type.
type StatisticsASType struct {
	// ASType is the type of the network, as the API names it.
	ASType                string `json:"astype" jsonschema:"The type of the network, as the API names it."`
	TotalRequests         int64  `json:"total_requests" jsonschema:"All requests."`
	TotalCachedRequests   int64  `json:"total_cached_requests" jsonschema:"Requests answered from the cache."`
	TotalUncachedRequests int64  `json:"total_uncached_requests" jsonschema:"Requests passed to the origin."`
	TotalTraffic          int64  `json:"total_traffic" jsonschema:"All traffic in bytes."`
	TotalCachedTraffic    int64  `json:"total_cached_traffic" jsonschema:"Traffic delivered from the cache in bytes."`
	TotalUncachedTraffic  int64  `json:"total_uncached_traffic" jsonschema:"Traffic delivered from the origin in bytes."`
}

// StatisticsHistogram is the answer of GetStatisticsHistogramContext: one series per group.
type StatisticsHistogram struct {
	// Groups holds one series per group. The key names the group as the API names it: the
	// subdomain for most charts. The charts that split by another attribute have the
	// treatment type, the type of the network or the status code in the form "TYPE_404" as
	// key. Every subdomain of the filter has a group in every chart, also without a value.
	Groups map[string]StatisticsHistogramGroup `json:"group" jsonschema:"One series per group, keyed by the name of the group as the API names it: the subdomain for most charts. Every subdomain of the filter has a group, also without a value."`
}

// StatisticsHistogramGroup is one series of a StatisticsHistogram.
type StatisticsHistogramGroup struct {
	// Graph holds the data points of the group.
	Graph StatisticsGraph `json:"graphData" jsonschema:"The data points of the group."`
}

// decodeStatisticsReport decodes the answer of a statistics report into definition.Result.
// These answers carry the report itself, not the usual envelope with a "data" list. An
// empty body (status 204, nothing to report on) and a JSON null decode to the zero value.
func decodeStatisticsReport[T any](resp *http.Response, _ APIMethod) (any, error) {
	result := new(T)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	body = bytes.TrimSpace(body)
	if len(body) == 0 || bytes.Equal(body, []byte("null")) {
		return result, nil
	}

	// The API refuses a report with an error status, which never gets here. A report that
	// was refused with a successful status would decode to an empty report, so the error
	// envelope is looked for. No report has an "error" attribute of its own.
	if body[0] == '{' {
		var envelope statisticsEnvelope
		if err := json.Unmarshal(body, &envelope); err == nil && envelope.Error {
			return nil, newAPIErrorFromEnvelope(resp.StatusCode, envelope.ErrorMessage, envelope.ViolationList)
		}
	}

	if err := json.Unmarshal(body, result); err != nil {
		return nil, err
	}

	return result, nil
}

// The API reads the start and the end of a report as Unix timestamps with ten digits.
const (
	statisticsTimeMin = 1_000_000_000
	statisticsTimeMax = 9_999_999_999
)

// statisticsTimeRange returns the start and the end of a report as Unix timestamps in
// seconds, as the API expects them in the path. It refuses what the API refuses with a
// message that does not name the reason.
func statisticsTimeRange(start, end time.Time) (int64, int64, error) {
	if start.IsZero() || end.IsZero() {
		return 0, 0, errors.New("the start and the end of the time range are required")
	}

	from, to := start.Unix(), end.Unix()

	if from < statisticsTimeMin || to > statisticsTimeMax {
		return 0, 0, fmt.Errorf("the time range has to lie between %s and %s", time.Unix(statisticsTimeMin, 0).UTC().Format(time.RFC3339), time.Unix(statisticsTimeMax, 0).UTC().Format(time.RFC3339))
	}

	if from >= to {
		return 0, 0, errors.New("the start of the time range has to be at least one second before its end")
	}

	return from, to, nil
}

// statisticsReport runs the statistics report with the passed name and returns its result.
func statisticsReport[T any](ctx context.Context, api *API, name string, filter *StatisticsFilter, pathValues ...any) (*T, error) {
	definition, ok := api.methods[name]
	if !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", name)
	}

	definition.Action = fmt.Sprintf(definition.Action, pathValues...)

	var (
		result any
		err    error
	)

	if definition.Method == http.MethodGet {
		result, err = api.call(ctx, definition)
	} else {
		if filter == nil || len(filter.Domains)+len(filter.SubDomains) == 0 {
			return nil, errors.New("the filter needs at least one domain or subdomain")
		}

		result, err = api.call(ctx, definition, filter)
	}

	if err != nil {
		return nil, err
	}

	report, ok := result.(*T)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return report, nil
}

// GetStatisticsTotalsContext returns the requests and the traffic between start and end:
// the totals and their course over time.
//
// With a nil filter the report covers every subdomain the user may read. With a filter it
// covers the domains and subdomains of the filter.
func (api *API) GetStatisticsTotalsContext(ctx context.Context, start, end time.Time, filter *StatisticsFilter) (*StatisticsTotals, error) {
	from, to, err := statisticsTimeRange(start, end)
	if err != nil {
		return nil, err
	}

	if filter == nil {
		return statisticsReport[StatisticsTotals](ctx, api, "getStatisticsTotals", nil, from, to)
	}

	return statisticsReport[StatisticsTotals](ctx, api, "getStatisticsTotalsFiltered", filter, from, to)
}

// GetStatisticsTrafficContext returns the traffic between start and end of every subdomain
// the user may read, in bytes: all traffic, the cached and the uncached part.
func (api *API) GetStatisticsTrafficContext(ctx context.Context, start, end time.Time) (*StatisticsTraffic, error) {
	from, to, err := statisticsTimeRange(start, end)
	if err != nil {
		return nil, err
	}

	return statisticsReport[StatisticsTraffic](ctx, api, "getStatisticsTraffic", nil, from, to)
}

// ListStatisticsStatusCodesContext returns the number of requests per HTTP status code
// between start and end. The API counts a fixed set of status codes and returns every one
// of them, also those without a request, ordered by the number of requests.
func (api *API) ListStatisticsStatusCodesContext(ctx context.Context, start, end time.Time, filter *StatisticsFilter) ([]StatisticsStatusCode, error) {
	from, to, err := statisticsTimeRange(start, end)
	if err != nil {
		return nil, err
	}

	list, err := statisticsReport[[]StatisticsStatusCode](ctx, api, "listStatisticsStatusCodes", filter, from, to)
	if err != nil {
		return nil, err
	}

	return *list, nil
}

// ListStatisticsTopURLsContext returns the URLs the origin delivered the most traffic for
// between start and end, up to ten and ordered by StatisticsURL.Cost.
func (api *API) ListStatisticsTopURLsContext(ctx context.Context, start, end time.Time, filter *StatisticsFilter) ([]StatisticsURL, error) {
	from, to, err := statisticsTimeRange(start, end)
	if err != nil {
		return nil, err
	}

	list, err := statisticsReport[[]StatisticsURL](ctx, api, "listStatisticsTopURLs", filter, from, to)
	if err != nil {
		return nil, err
	}

	return *list, nil
}

// ListStatisticsCachedURLsContext returns the URLs that were answered from the cache most
// often between start and end, up to ten and ordered by StatisticsURL.Count.
func (api *API) ListStatisticsCachedURLsContext(ctx context.Context, start, end time.Time, filter *StatisticsFilter) ([]StatisticsURL, error) {
	from, to, err := statisticsTimeRange(start, end)
	if err != nil {
		return nil, err
	}

	list, err := statisticsReport[[]StatisticsURL](ctx, api, "listStatisticsCachedURLs", filter, from, to)
	if err != nil {
		return nil, err
	}

	return *list, nil
}

// ListStatisticsCountriesContext returns the requests and the traffic between start and end
// per country. sortBy is one of the StatisticsCountrySort constants, direction is
// StatisticsSortAscending or StatisticsSortDescending. An empty sortBy sorts by the number of
// requests, an empty direction sorts descending.
func (api *API) ListStatisticsCountriesContext(ctx context.Context, start, end time.Time, sortBy, direction string, filter *StatisticsFilter) ([]StatisticsCountry, error) {
	from, to, err := statisticsTimeRange(start, end)
	if err != nil {
		return nil, err
	}

	if sortBy == "" {
		sortBy = StatisticsCountrySortRequests
	}

	if direction == "" {
		direction = StatisticsSortDescending
	}

	list, err := statisticsReport[[]StatisticsCountry](ctx, api, "listStatisticsCountries", filter, from, to, url.PathEscape(sortBy), url.PathEscape(direction))
	if err != nil {
		return nil, err
	}

	return *list, nil
}

// GetStatisticsHistogramContext returns the course of one figure between start and end, as
// one series per subdomain or per other group of the chart.
//
// chart is one of the StatisticsChart constants, interval one of the StatisticsInterval
// constants (an empty interval is StatisticsIntervalHourly). Without compressed the answer
// has a data point for every period. With compressed the API leaves out the data points with
// the value 0, apart from one next to each gap and at the start and the end of the time
// range.
func (api *API) GetStatisticsHistogramContext(ctx context.Context, start, end time.Time, chart, interval string, compressed bool, filter *StatisticsFilter) (*StatisticsHistogram, error) {
	from, to, err := statisticsTimeRange(start, end)
	if err != nil {
		return nil, err
	}

	if chart == "" {
		return nil, errors.New("the chart is required")
	}

	if interval == "" {
		interval = StatisticsIntervalHourly
	}

	compressedValue := 0
	if compressed {
		compressedValue = 1
	}

	// The last path value asks for sums. It has no effect on the answer, so it stays 0.
	return statisticsReport[StatisticsHistogram](ctx, api, "getStatisticsHistogram", filter, from, to, url.PathEscape(chart), url.PathEscape(interval), compressedValue, 0)
}
