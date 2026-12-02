package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The time range of the statistics report tests: one day.
var (
	statisticsReportStart = time.Unix(1764547200, 0)
	statisticsReportEnd   = time.Unix(1764633600, 0)
)

const statisticsReportRange = "/1764547200/1764633600"

func statisticsReportFilter() *StatisticsFilter {
	return &StatisticsFilter{SubDomains: []string{"www.example.com"}}
}

func TestStatisticsReportMethodsAreRegistered(t *testing.T) {
	methods := initializeMethods()

	for name, definition := range getStatisticsMethods() {
		registered, ok := methods[name]
		if !ok {
			t.Errorf("Expected to find [%s] in the methods variable", name)
			continue
		}

		if registered.Name != name || definition.Name != name {
			t.Errorf("Expected the name [%s], got [%s]", name, registered.Name)
		}

		if definition.ResponseDecodeFunc == nil {
			t.Errorf("Expected [%s] to have a decode function", name)
		}
	}
}

func TestGetStatisticsTotalsWithoutFilter(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /statistics/total-domain-requests" + statisticsReportRange: {
			Status: http.StatusOK,
			Body: `{
				"graph": {
					"total_requests": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 120}, {"x": 1764550800000, "y": 80.5}]},
					"total_uncached_requests": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 20}]},
					"total_blocked_requests": {"name": "", "max": 0, "sum": 0, "data": null},
					"total_cached_requests": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 100}]},
					"total_redirect_requests": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 3}]},
					"total_verified_requests": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 4}]},
					"total_ingress_traffic": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 512}]},
					"total_egress_traffic": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 2048}]}
				},
				"data": {
					"total_requests": 200, "total_https_requests": 190, "total_non_https_requests": 10,
					"total_blocked_requests": 5, "total_cached_requests": 150, "total_uncached_requests": 45,
					"total_redirect_requests": 3, "total_verified_requests": 4,
					"total_traffic": 4096, "total_ingress_traffic": 512, "total_egress_traffic": 3584,
					"total_cached_traffic": 3000, "total_uncached_traffic": 500, "total_other_traffic": 84,
					"mean_requests_ps": 0.0023, "mean_blocked_requests_ps": 0.0001, "mean_cached_requests_ps": 0.0017,
					"mean_uncached_requests_ps": 0.0005, "mean_redirect_requests_ps": 0.00003, "mean_verified_requests_ps": 0.00004,
					"mean_traffic_ps": 0.047, "mean_cached_traffic_ps": 0.034, "mean_uncached_traffic_ps": 0.005,
					"upstream_time_avg": 0.125
				}
			}`,
		},
	})

	totals, err := api.GetStatisticsTotalsContext(context.Background(), statisticsReportStart, statisticsReportEnd, nil)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	request := requests.last(t)
	if request.Method != http.MethodGet {
		t.Errorf("Expected a GET request, got [%s]", request.Method)
	}

	if len(request.Body) != 0 {
		t.Errorf("Expected no request body, got [%s]", request.Body)
	}

	expectedData := StatisticsTotalsData{
		TotalRequests: 200, TotalHTTPSRequests: 190, TotalNonHTTPSRequests: 10,
		TotalBlockedRequests: 5, TotalCachedRequests: 150, TotalUncachedRequests: 45,
		TotalRedirectRequests: 3, TotalVerifiedRequests: 4,
		TotalTraffic: 4096, TotalIngressTraffic: 512, TotalEgressTraffic: 3584,
		TotalCachedTraffic: 3000, TotalUncachedTraffic: 500, TotalOtherTraffic: 84,
		MeanRequestsPS: 0.0023, MeanBlockedRequestsPS: 0.0001, MeanCachedRequestsPS: 0.0017,
		MeanUncachedRequestsPS: 0.0005, MeanRedirectRequestsPS: 0.00003, MeanVerifiedRequestsPS: 0.00004,
		MeanTrafficPS: 0.047, MeanCachedTrafficPS: 0.034, MeanUncachedTrafficPS: 0.005,
		UpstreamTimeAvg: 0.125,
	}
	if totals.Data != expectedData {
		t.Errorf("Expected the totals %+v, got %+v", expectedData, totals.Data)
	}

	expectedPoints := []StatisticsGraphPoint{{X: 1764547200000, Y: 120}, {X: 1764550800000, Y: 80.5}}
	if !reflect.DeepEqual(totals.Graph.TotalRequests.Points, expectedPoints) {
		t.Errorf("Expected the points %+v, got %+v", expectedPoints, totals.Graph.TotalRequests.Points)
	}

	if !totals.Graph.TotalRequests.Points[1].Time().Equal(statisticsReportStart.Add(time.Hour)) {
		t.Errorf("Expected the time of the second point to be one hour after the start, got [%s]", totals.Graph.TotalRequests.Points[1].Time())
	}

	if totals.Graph.TotalBlockedRequests.Points != nil {
		t.Errorf("Expected no points for a series without data, got %+v", totals.Graph.TotalBlockedRequests.Points)
	}

	series := map[string]StatisticsGraph{
		"total_uncached_requests": totals.Graph.TotalUncachedRequests,
		"total_cached_requests":   totals.Graph.TotalCachedRequests,
		"total_redirect_requests": totals.Graph.TotalRedirectRequests,
		"total_verified_requests": totals.Graph.TotalVerifiedRequests,
		"total_ingress_traffic":   totals.Graph.TotalIngressTraffic,
		"total_egress_traffic":    totals.Graph.TotalEgressTraffic,
	}
	expectedValues := map[string]float64{
		"total_uncached_requests": 20,
		"total_cached_requests":   100,
		"total_redirect_requests": 3,
		"total_verified_requests": 4,
		"total_ingress_traffic":   512,
		"total_egress_traffic":    2048,
	}
	for name, graph := range series {
		if len(graph.Points) != 1 || graph.Points[0].Y != expectedValues[name] {
			t.Errorf("Expected the series [%s] to hold the value %v, got %+v", name, expectedValues[name], graph.Points)
		}
	}
}

func TestGetStatisticsTotalsWithFilter(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /statistics/total-domain-requests" + statisticsReportRange: {
			Status: http.StatusOK,
			Body:   `{"graph": {"total_requests": {"data": [{"x": 1764547200000, "y": 7}]}}, "data": {"total_requests": 7}}`,
		},
	})

	filter := &StatisticsFilter{Domains: []string{"example.com"}, SubDomains: []string{"www.example.net"}}

	totals, err := api.GetStatisticsTotalsContext(context.Background(), statisticsReportStart, statisticsReportEnd, filter)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if totals.Data.TotalRequests != 7 || len(totals.Graph.TotalRequests.Points) != 1 {
		t.Errorf("Expected the report of the answer, got %+v", totals)
	}

	request := requests.last(t)
	if request.Method != http.MethodPost {
		t.Errorf("Expected a POST request, got [%s]", request.Method)
	}

	var sent map[string][]string
	if err := json.Unmarshal(request.Body, &sent); err != nil {
		t.Fatalf("Expected a JSON object of lists as request body, got [%s]: %v", request.Body, err)
	}

	expected := map[string][]string{"domains": {"example.com"}, "subDomains": {"www.example.net"}}
	if !reflect.DeepEqual(sent, expected) {
		t.Errorf("Expected the request body %v, got %v", expected, sent)
	}
}

func TestStatisticsFilterLeavesOutEmptyLists(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /statistics/http-status-codes" + statisticsReportRange: {Status: http.StatusOK, Body: `[]`},
	})

	_, err := api.ListStatisticsStatusCodesContext(context.Background(), statisticsReportStart, statisticsReportEnd, &StatisticsFilter{Domains: []string{"example.com"}})
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if body := string(requests.last(t).Body); body != `{"domains":["example.com"]}` {
		t.Errorf("Expected only the domains in the request body, got [%s]", body)
	}
}

// Without a subdomain the user may read, the API answers status 204 without a body.
func TestGetStatisticsReportsWithoutContent(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /statistics/total-domain-requests" + statisticsReportRange: {Status: http.StatusNoContent},
		"GET /statistics/total-domain-traffic" + statisticsReportRange:  {Status: http.StatusNoContent},
	})

	totals, err := api.GetStatisticsTotalsContext(context.Background(), statisticsReportStart, statisticsReportEnd, nil)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if totals == nil || !reflect.DeepEqual(*totals, StatisticsTotals{}) {
		t.Errorf("Expected an empty report, got %+v", totals)
	}

	traffic, err := api.GetStatisticsTrafficContext(context.Background(), statisticsReportStart, statisticsReportEnd)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if traffic == nil || !reflect.DeepEqual(*traffic, StatisticsTraffic{}) {
		t.Errorf("Expected an empty report, got %+v", traffic)
	}
}

func TestGetStatisticsTraffic(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /statistics/total-domain-traffic" + statisticsReportRange: {
			Status: http.StatusOK,
			Body: `{
				"total_traffic": {"name": "", "max": 0, "sum": 4096, "data": [{"x": 1764547200000, "y": 1024}, {"x": 1764550800000, "y": 3072}]},
				"total_uncached_traffic": {"name": "", "max": 0, "sum": 1096, "data": [{"x": 1764547200000, "y": 1096}]},
				"total_cached_traffic": {"name": "", "max": 0, "sum": 3000, "data": [{"x": 1764550800000, "y": 3000}]}
			}`,
		},
	})

	traffic, err := api.GetStatisticsTrafficContext(context.Background(), statisticsReportStart, statisticsReportEnd)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if request := requests.last(t); request.Method != http.MethodGet || len(request.Body) != 0 {
		t.Errorf("Expected a GET request without a body, got [%s] with [%s]", request.Method, request.Body)
	}

	if traffic.TotalTraffic.Sum != 4096 || len(traffic.TotalTraffic.Points) != 2 {
		t.Errorf("Expected the total traffic with the sum 4096 and two points, got %+v", traffic.TotalTraffic)
	}

	if traffic.TotalUncachedTraffic.Sum != 1096 || traffic.TotalCachedTraffic.Sum != 3000 {
		t.Errorf("Expected the sums 1096 and 3000, got %d and %d", traffic.TotalUncachedTraffic.Sum, traffic.TotalCachedTraffic.Sum)
	}
}

func TestListStatisticsStatusCodes(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /statistics/http-status-codes" + statisticsReportRange: {
			Status: http.StatusOK,
			Body:   `[{"status_code": 200, "value": 1500}, {"status_code": 404, "value": 12}, {"status_code": 503, "value": 0}]`,
		},
	})

	codes, err := api.ListStatisticsStatusCodesContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	expected := []StatisticsStatusCode{{StatusCode: 200, Value: 1500}, {StatusCode: 404, Value: 12}, {StatusCode: 503, Value: 0}}
	if !reflect.DeepEqual(codes, expected) {
		t.Errorf("Expected %+v, got %+v", expected, codes)
	}

	if body := string(requests.last(t).Body); body != `{"subDomains":["www.example.com"]}` {
		t.Errorf("Expected the filter as request body, got [%s]", body)
	}
}

func TestListStatisticsURLs(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /statistics/top-urls" + statisticsReportRange: {
			Status: http.StatusOK,
			Body:   `[{"url": "/search", "count": 40, "cost": 9000}, {"url": "/", "count": 900, "cost": 1200}]`,
		},
		"POST /statistics/cached-urls" + statisticsReportRange: {
			Status: http.StatusOK,
			Body:   `[{"url": "/assets/app.css", "count": 700}, {"url": "/assets/app.js", "count": 650}]`,
		},
	})

	top, err := api.ListStatisticsTopURLsContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	expectedTop := []StatisticsURL{{URL: "/search", Count: 40, Cost: 9000}, {URL: "/", Count: 900, Cost: 1200}}
	if !reflect.DeepEqual(top, expectedTop) {
		t.Errorf("Expected %+v, got %+v", expectedTop, top)
	}

	if request := requests.last(t); request.Path != "/statistics/top-urls"+statisticsReportRange {
		t.Errorf("Expected the route of the top URLs, got [%s]", request.Path)
	}

	cached, err := api.ListStatisticsCachedURLsContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	expectedCached := []StatisticsURL{{URL: "/assets/app.css", Count: 700}, {URL: "/assets/app.js", Count: 650}}
	if !reflect.DeepEqual(cached, expectedCached) {
		t.Errorf("Expected %+v, got %+v", expectedCached, cached)
	}

	if request := requests.last(t); request.Path != "/statistics/cached-urls"+statisticsReportRange {
		t.Errorf("Expected the route of the cached URLs, got [%s]", request.Path)
	}
}

// An answer without entries is read as an empty list, whether it arrives as null, as an
// empty list or without a body.
func TestListStatisticsReportsWithoutEntries(t *testing.T) {
	for name, response := range map[string]testResponse{
		"null":       {Status: http.StatusOK, Body: `null`},
		"empty list": {Status: http.StatusOK, Body: `[]`},
		"no body":    {Status: http.StatusOK},
		"no content": {Status: http.StatusNoContent},
	} {
		t.Run(name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /statistics/top-urls" + statisticsReportRange:                           response,
				"POST /statistics/http-status-codes" + statisticsReportRange:                  response,
				"POST /statistics/world-map" + statisticsReportRange + "/total_requests/desc": response,
			})

			urls, err := api.ListStatisticsTopURLsContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
			if err != nil || len(urls) != 0 {
				t.Errorf("Expected no URLs and no error, got %+v and [%v]", urls, err)
			}

			codes, err := api.ListStatisticsStatusCodesContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
			if err != nil || len(codes) != 0 {
				t.Errorf("Expected no status codes and no error, got %+v and [%v]", codes, err)
			}

			countries, err := api.ListStatisticsCountriesContext(context.Background(), statisticsReportStart, statisticsReportEnd, "", "", statisticsReportFilter())
			if err != nil || len(countries) != 0 {
				t.Errorf("Expected no countries and no error, got %+v and [%v]", countries, err)
			}
		})
	}
}

func TestListStatisticsCountries(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /statistics/world-map" + statisticsReportRange + "/total_blocked_requests/asc": {
			Status: http.StatusOK,
			Body: `[
				{"country_code": "DE", "total_requests": 1000, "total_cached_requests": 700, "total_uncached_requests": 250,
				 "total_blocked_requests": 50, "total_redirect_requests": 6, "total_verified_requests": 8,
				 "total_traffic": 8192, "total_cached_traffic": 6000, "total_uncached_traffic": 2192,
				 "astype": [
					{"astype": "isp", "total_requests": 900, "total_cached_requests": 650, "total_uncached_requests": 200,
					 "total_traffic": 7000, "total_cached_traffic": 5500, "total_uncached_traffic": 1500},
					{"astype": "hosting", "total_requests": 100, "total_cached_requests": 50, "total_uncached_requests": 50,
					 "total_traffic": 1192, "total_cached_traffic": 500, "total_uncached_traffic": 692}
				 ]},
				{"country_code": "FR", "total_requests": 10, "total_cached_requests": 0, "total_uncached_requests": 10,
				 "total_blocked_requests": 0, "total_redirect_requests": 0, "total_verified_requests": 0,
				 "total_traffic": 100, "total_cached_traffic": 0, "total_uncached_traffic": 100, "astype": null}
			]`,
		},
		"POST /statistics/world-map" + statisticsReportRange + "/total_requests/desc": {Status: http.StatusOK, Body: `[{"country_code": "DE", "total_requests": 1000}]`},
	})

	countries, err := api.ListStatisticsCountriesContext(context.Background(), statisticsReportStart, statisticsReportEnd, StatisticsCountrySortBlockedRequests, StatisticsSortAscending, statisticsReportFilter())
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	expected := []StatisticsCountry{
		{
			CountryCode: "DE", TotalRequests: 1000, TotalCachedRequests: 700, TotalUncachedRequests: 250,
			TotalBlockedRequests: 50, TotalRedirectRequests: 6, TotalVerifiedRequests: 8,
			TotalTraffic: 8192, TotalCachedTraffic: 6000, TotalUncachedTraffic: 2192,
			ASTypes: []StatisticsASType{
				{ASType: "isp", TotalRequests: 900, TotalCachedRequests: 650, TotalUncachedRequests: 200, TotalTraffic: 7000, TotalCachedTraffic: 5500, TotalUncachedTraffic: 1500},
				{ASType: "hosting", TotalRequests: 100, TotalCachedRequests: 50, TotalUncachedRequests: 50, TotalTraffic: 1192, TotalCachedTraffic: 500, TotalUncachedTraffic: 692},
			},
		},
		{CountryCode: "FR", TotalRequests: 10, TotalUncachedRequests: 10, TotalTraffic: 100, TotalUncachedTraffic: 100},
	}
	if !reflect.DeepEqual(countries, expected) {
		t.Errorf("Expected %+v, got %+v", expected, countries)
	}

	if body := string(requests.last(t).Body); body != `{"subDomains":["www.example.com"]}` {
		t.Errorf("Expected the filter as request body, got [%s]", body)
	}

	// Without a sort attribute and a direction the countries with the most requests come first.
	countries, err = api.ListStatisticsCountriesContext(context.Background(), statisticsReportStart, statisticsReportEnd, "", "", statisticsReportFilter())
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(countries) != 1 || countries[0].CountryCode != "DE" {
		t.Errorf("Expected the answer of the default sort order, got %+v", countries)
	}

	if request := requests.last(t); request.Path != "/statistics/world-map"+statisticsReportRange+"/total_requests/desc" {
		t.Errorf("Expected the default sort order in the path, got [%s]", request.Path)
	}
}

func TestGetStatisticsHistogram(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /statistics/histogram" + statisticsReportRange + "/total-requests/daily/1/0": {
			Status: http.StatusOK,
			Body: `{"group": {
				"www.example.com": {"graphData": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 42}]}},
				"shop.example.com": {"graphData": {"name": "", "max": 0, "sum": 0, "data": [{"x": 1764547200000, "y": 0}, {"x": 1764633600000, "y": 0}]}}
			}}`,
		},
		"POST /statistics/histogram" + statisticsReportRange + "/requests-by-status-code/hourly/0/0": {
			Status: http.StatusOK,
			Body: `{"group": {
				"TYPE_200": {"graphData": {"data": [{"x": 1764547200000, "y": 9}]}},
				"TYPE_404": {"graphData": {"data": [{"x": 1764547200000, "y": 1}]}},
				"www.example.com": {"graphData": {"data": null}},
				"shop.example.com": {"graphData": {"data": null}}
			}}`,
		},
	})

	filter := &StatisticsFilter{SubDomains: []string{"www.example.com", "shop.example.com"}}

	histogram, err := api.GetStatisticsHistogramContext(context.Background(), statisticsReportStart, statisticsReportEnd, StatisticsChartRequests, StatisticsIntervalDaily, true, filter)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(histogram.Groups) != 2 {
		t.Fatalf("Expected two groups, got %+v", histogram.Groups)
	}

	expectedPoints := []StatisticsGraphPoint{{X: 1764547200000, Y: 42}}
	if points := histogram.Groups["www.example.com"].Graph.Points; !reflect.DeepEqual(points, expectedPoints) {
		t.Errorf("Expected the points %+v, got %+v", expectedPoints, points)
	}

	// A compressed group without data has a point with the value 0 at both ends of the range.
	expectedEmpty := []StatisticsGraphPoint{{X: 1764547200000}, {X: 1764633600000}}
	if points := histogram.Groups["shop.example.com"].Graph.Points; !reflect.DeepEqual(points, expectedEmpty) {
		t.Errorf("Expected the points %+v for a subdomain without data, got %+v", expectedEmpty, points)
	}

	if body := string(requests.last(t).Body); body != `{"subDomains":["www.example.com","shop.example.com"]}` {
		t.Errorf("Expected the filter as request body, got [%s]", body)
	}

	// An empty interval is the hourly one. Without compression the path carries a 0.
	histogram, err = api.GetStatisticsHistogramContext(context.Background(), statisticsReportStart, statisticsReportEnd, StatisticsChartRequestsByStatusCode, "", false, filter)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	// The status codes come as "TYPE_<code>". The subdomains of the filter have a group as
	// well, which has no points.
	if len(histogram.Groups) != 4 || len(histogram.Groups["TYPE_404"].Graph.Points) != 1 {
		t.Errorf("Expected one group per status code and per subdomain, got %+v", histogram.Groups)
	}

	if group, ok := histogram.Groups["shop.example.com"]; !ok || group.Graph.Points != nil {
		t.Errorf("Expected a group without points for a subdomain, got %+v", group)
	}
}

func TestGetStatisticsHistogramRequiresChart(t *testing.T) {
	api, requests := newTestAPI(t, nil)

	_, err := api.GetStatisticsHistogramContext(context.Background(), statisticsReportStart, statisticsReportEnd, "", StatisticsIntervalDaily, false, statisticsReportFilter())
	if err == nil {
		t.Fatal("Expected an error for a missing chart")
	}

	if len(requests.all()) != 0 {
		t.Errorf("Expected no request, got %+v", requests.all())
	}
}

// A value in the path cannot change the route.
func TestStatisticsReportEscapesPathValues(t *testing.T) {
	var escapedPath string
	api := newTestAPIWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		escapedPath = r.URL.EscapedPath()
		_, _ = w.Write([]byte(`[]`))
	})

	_, err := api.ListStatisticsCountriesContext(context.Background(), statisticsReportStart, statisticsReportEnd, "total_requests/../x", "desc?a=b", statisticsReportFilter())
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	expected := "/statistics/world-map" + statisticsReportRange + "/total_requests%2F..%2Fx/desc%3Fa=b"
	if escapedPath != expected {
		t.Errorf("Expected the path [%s], got [%s]", expected, escapedPath)
	}
}

func TestStatisticsReportsRequireFilter(t *testing.T) {
	api, requests := newTestAPI(t, nil)
	ctx := context.Background()

	for name, filter := range map[string]*StatisticsFilter{
		"nil":         nil,
		"empty":       {},
		"empty lists": {Domains: []string{}, SubDomains: []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			calls := map[string]func() error{
				"status codes": func() error {
					_, err := api.ListStatisticsStatusCodesContext(ctx, statisticsReportStart, statisticsReportEnd, filter)
					return err
				},
				"top URLs": func() error {
					_, err := api.ListStatisticsTopURLsContext(ctx, statisticsReportStart, statisticsReportEnd, filter)
					return err
				},
				"cached URLs": func() error {
					_, err := api.ListStatisticsCachedURLsContext(ctx, statisticsReportStart, statisticsReportEnd, filter)
					return err
				},
				"countries": func() error {
					_, err := api.ListStatisticsCountriesContext(ctx, statisticsReportStart, statisticsReportEnd, "", "", filter)
					return err
				},
				"histogram": func() error {
					_, err := api.GetStatisticsHistogramContext(ctx, statisticsReportStart, statisticsReportEnd, StatisticsChartTraffic, "", false, filter)
					return err
				},
			}

			// A nil filter selects the report over all subdomains for the totals, every
			// other filter without an entry is refused there as well.
			if filter != nil {
				calls["totals"] = func() error {
					_, err := api.GetStatisticsTotalsContext(ctx, statisticsReportStart, statisticsReportEnd, filter)
					return err
				}
			}

			for report, call := range calls {
				if err := call(); err == nil || !strings.Contains(err.Error(), "at least one domain or subdomain") {
					t.Errorf("Expected the %s report to refuse the filter, got [%v]", report, err)
				}
			}
		})
	}

	if len(requests.all()) != 0 {
		t.Errorf("Expected no request, got %+v", requests.all())
	}
}

func TestStatisticsReportsCheckTimeRange(t *testing.T) {
	api, requests := newTestAPI(t, nil)
	ctx := context.Background()

	for name, timeRange := range map[string][2]time.Time{
		"no start":        {{}, statisticsReportEnd},
		"no end":          {statisticsReportStart, {}},
		"end before":      {statisticsReportEnd, statisticsReportStart},
		"start equals":    {statisticsReportStart, statisticsReportStart},
		"same second":     {statisticsReportStart, statisticsReportStart.Add(500 * time.Millisecond)},
		"start too early": {time.Unix(statisticsTimeMin-1, 0), statisticsReportEnd},
		"end too late":    {statisticsReportStart, time.Unix(statisticsTimeMax+1, 0)},
	} {
		t.Run(name, func(t *testing.T) {
			start, end := timeRange[0], timeRange[1]

			calls := map[string]func() error{
				"totals": func() error {
					_, err := api.GetStatisticsTotalsContext(ctx, start, end, nil)
					return err
				},
				"traffic": func() error {
					_, err := api.GetStatisticsTrafficContext(ctx, start, end)
					return err
				},
				"status codes": func() error {
					_, err := api.ListStatisticsStatusCodesContext(ctx, start, end, statisticsReportFilter())
					return err
				},
				"top URLs": func() error {
					_, err := api.ListStatisticsTopURLsContext(ctx, start, end, statisticsReportFilter())
					return err
				},
				"cached URLs": func() error {
					_, err := api.ListStatisticsCachedURLsContext(ctx, start, end, statisticsReportFilter())
					return err
				},
				"countries": func() error {
					_, err := api.ListStatisticsCountriesContext(ctx, start, end, "", "", statisticsReportFilter())
					return err
				},
				"histogram": func() error {
					_, err := api.GetStatisticsHistogramContext(ctx, start, end, StatisticsChartTraffic, "", false, statisticsReportFilter())
					return err
				},
			}

			for report, call := range calls {
				if err := call(); err == nil || !strings.Contains(err.Error(), "time range") {
					t.Errorf("Expected the %s report to refuse the time range, got [%v]", report, err)
				}
			}
		})
	}

	if len(requests.all()) != 0 {
		t.Errorf("Expected no request, got %+v", requests.all())
	}
}

// The path carries whole seconds, whatever the location and the precision of the passed times.
func TestStatisticsReportSendsUnixSeconds(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /statistics/total-domain-traffic" + statisticsReportRange: {Status: http.StatusOK, Body: `{}`},
	})

	zone := time.FixedZone("UTC+2", 2*60*60)
	start := statisticsReportStart.In(zone).Add(999 * time.Millisecond)
	end := statisticsReportEnd.In(zone).Add(time.Millisecond)

	if _, err := api.GetStatisticsTrafficContext(context.Background(), start, end); err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if request := requests.last(t); request.Path != "/statistics/total-domain-traffic"+statisticsReportRange {
		t.Errorf("Expected the time range in seconds in the path, got [%s]", request.Path)
	}
}

func TestStatisticsReportReturnsAPIError(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /statistics/histogram" + statisticsReportRange + "/total-traffic/2m/0/0": {
			Status: http.StatusBadRequest,
			Body:   `{"error": true, "violationList": [{"message": "Too many data points. Shorten the time period or increase the time interval."}]}`,
		},
		"POST /statistics/top-urls" + statisticsReportRange: {Status: http.StatusForbidden},
		"POST /statistics/histogram" + statisticsReportRange + "/unknown-chart/hourly/0/0": {
			Status: http.StatusForbidden,
			Body:   `{"error": true, "violationList": [{"message": "The entity does not exist."}]}`,
		},
	})

	_, err := api.GetStatisticsHistogramContext(context.Background(), statisticsReportStart, statisticsReportEnd, StatisticsChartTraffic, StatisticsIntervalTwoMinutes, false, statisticsReportFilter())

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got [%v]", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest || len(apiErr.Violations) != 1 || !strings.HasPrefix(apiErr.Violations[0].Message, "Too many data points") {
		t.Errorf("Expected status 400 with the violation of the API, got %+v", apiErr)
	}

	_, err = api.ListStatisticsTopURLsContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got [%v]", err)
	}

	// A filter without anything the user may read is answered with status 403 and no body.
	if apiErr.StatusCode != http.StatusForbidden || len(apiErr.Violations) != 0 {
		t.Errorf("Expected status 403 without a violation, got %+v", apiErr)
	}

	// A value the route does not know, like an unknown chart, is answered with status 403 too,
	// but with a violation.
	_, err = api.GetStatisticsHistogramContext(context.Background(), statisticsReportStart, statisticsReportEnd, "unknown-chart", "", false, statisticsReportFilter())
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got [%v]", err)
	}

	if apiErr.StatusCode != http.StatusForbidden || len(apiErr.Violations) != 1 || apiErr.Violations[0].Message != "The entity does not exist." {
		t.Errorf("Expected status 403 with the violation of the API, got %+v", apiErr)
	}
}

// An error envelope with a successful status must not be read as an empty report.
func TestStatisticsReportReturnsErrorEnvelopeOfSuccessfulAnswer(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /statistics/total-domain-requests" + statisticsReportRange: {
			Status: http.StatusOK,
			Body:   `{"error": true, "errorMessage": "refused", "violationList": [{"propertyPath": "startTime", "message": "not allowed"}]}`,
		},
	})

	totals, err := api.GetStatisticsTotalsContext(context.Background(), statisticsReportStart, statisticsReportEnd, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got [%v] and %+v", err, totals)
	}

	if apiErr.ErrorMessage != "refused" || len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "startTime" {
		t.Errorf("Expected the message and the violation of the envelope, got %+v", apiErr)
	}
}

func TestStatisticsReportRefusesUnexpectedBody(t *testing.T) {
	for name, body := range map[string]string{
		"no JSON":                   `<html>Bad Gateway</html>`,
		"list instead of an object": `[1, 2]`,
		"cut off":                   `{"total_traffic": {"sum": 1`,
	} {
		t.Run(name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"GET /statistics/total-domain-traffic" + statisticsReportRange: {Status: http.StatusOK, Body: body},
			})

			traffic, err := api.GetStatisticsTrafficContext(context.Background(), statisticsReportStart, statisticsReportEnd)
			if err == nil {
				t.Errorf("Expected an error, got %+v", traffic)
			}
		})
	}

	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /statistics/top-urls" + statisticsReportRange: {Status: http.StatusOK, Body: `{"url": "/"}`},
	})

	urls, err := api.ListStatisticsTopURLsContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
	if err == nil {
		t.Errorf("Expected an error for an object instead of a list, got %+v", urls)
	}
}

// A report read with GET comes from the cache the second time, a report sent with POST is
// never cached.
func TestStatisticsReportCaching(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /statistics/total-domain-traffic" + statisticsReportRange: {Status: http.StatusOK, Body: `{"total_traffic": {"sum": 5}}`},
		"POST /statistics/top-urls" + statisticsReportRange:            {Status: http.StatusOK, Body: `[{"url": "/", "count": 1}]`},
	})
	api.EnableCaching()

	for range 2 {
		traffic, err := api.GetStatisticsTrafficContext(context.Background(), statisticsReportStart, statisticsReportEnd)
		if err != nil || traffic.TotalTraffic.Sum != 5 {
			t.Fatalf("Expected the traffic report, got %+v and [%v]", traffic, err)
		}
	}

	if count := len(requests.all()); count != 1 {
		t.Errorf("Expected one request for two reads with caching, got %d", count)
	}

	for range 2 {
		urls, err := api.ListStatisticsTopURLsContext(context.Background(), statisticsReportStart, statisticsReportEnd, statisticsReportFilter())
		if err != nil || len(urls) != 1 {
			t.Fatalf("Expected the list of URLs, got %+v and [%v]", urls, err)
		}
	}

	if count := len(requests.all()); count != 3 {
		t.Errorf("Expected two more requests for two reports sent with POST, got %d requests", count)
	}
}
