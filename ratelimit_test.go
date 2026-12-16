package myrasec

import (
	"context"
	"errors"
	"math"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

// rateLimitTestAPI returns a client for a server that answers every request with a list of
// domains, and the number of requests the server got.
func rateLimitTestAPI(t *testing.T) (*API, *atomic.Int32) {
	t.Helper()

	hits := &atomic.Int32{}
	api := newTestAPIWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(domainsResponse))
	})

	return api, hits
}

// sendRequests sends the passed number of requests, one after the other, and returns how
// long that took.
func sendRequests(t *testing.T, api *API, n int) time.Duration {
	t.Helper()

	start := time.Now()
	for i := range n {
		if _, err := api.ListDomainsContext(context.Background(), nil); err != nil {
			t.Fatalf("Expected request %d to succeed but got %v", i+1, err)
		}
	}

	return time.Since(start)
}

func TestDefaultRateLimit(t *testing.T) {
	api, hits := rateLimitTestAPI(t)

	if limit := api.limiter.Limit(); limit != rate.Limit(DefaultRateLimit) {
		t.Errorf("Expected a limit of %d requests per second but got %v", DefaultRateLimit, limit)
	}

	if burst := api.limiter.Burst(); burst != 1 {
		t.Errorf("Expected one request at a time but got a burst of %d", burst)
	}

	// The first request is sent at once, each further one waits for a fifth of a second.
	if elapsed := sendRequests(t, api, 3); elapsed < 380*time.Millisecond {
		t.Errorf("Expected 3 requests to take 400 ms at 5 requests per second but they took %s", elapsed)
	}

	if hits.Load() != 3 {
		t.Errorf("Expected 3 requests but got %d", hits.Load())
	}
}

func TestSetRateLimit(t *testing.T) {
	tests := []struct {
		name              string
		requestsPerSecond float64
		expected          rate.Limit
	}{
		{"above the default", 20, rate.Limit(20)},
		{"below one request per second", 0.5, rate.Limit(0.5)},
		{"zero removes the limit", 0, rate.Inf},
		{"a negative value removes the limit", -3, rate.Inf},
		{"not a number removes the limit", math.NaN(), rate.Inf},
		{"infinity removes the limit", math.Inf(1), rate.Inf},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api, _ := rateLimitTestAPI(t)
			api.SetRateLimit(test.requestsPerSecond)

			if limit := api.limiter.Limit(); limit != test.expected {
				t.Errorf("Expected the limit %v but got %v", test.expected, limit)
			}

			if burst := api.limiter.Burst(); burst != 1 {
				t.Errorf("Expected one request at a time but got a burst of %d", burst)
			}
		})
	}
}

func TestSetRateLimitPacesRequests(t *testing.T) {
	api, hits := rateLimitTestAPI(t)
	api.SetRateLimit(50)

	// 10 waits of 20 ms. The default limit would need 2 seconds.
	elapsed := sendRequests(t, api, 11)
	if elapsed < 190*time.Millisecond {
		t.Errorf("Expected 11 requests to take 200 ms at 50 requests per second but they took %s", elapsed)
	}

	if elapsed > time.Second {
		t.Errorf("Expected 11 requests to be sent faster than at the default limit but they took %s", elapsed)
	}

	if hits.Load() != 11 {
		t.Errorf("Expected 11 requests but got %d", hits.Load())
	}
}

func TestRequestsAreNotPacedWithoutRateLimit(t *testing.T) {
	api, hits := rateLimitTestAPI(t)
	api.SetRateLimit(0)

	// The default limit would need 2 seconds.
	if elapsed := sendRequests(t, api, 11); elapsed > time.Second {
		t.Errorf("Expected 11 requests to be sent at once but they took %s", elapsed)
	}

	if hits.Load() != 11 {
		t.Errorf("Expected 11 requests but got %d", hits.Load())
	}
}

func TestRateLimitCanBeSetAgainAfterItWasRemoved(t *testing.T) {
	api, _ := rateLimitTestAPI(t)
	api.SetRateLimit(0)
	api.SetRateLimit(50)

	// 5 waits of 20 ms.
	if elapsed := sendRequests(t, api, 6); elapsed < 90*time.Millisecond {
		t.Errorf("Expected 6 requests to take 100 ms at 50 requests per second but they took %s", elapsed)
	}
}

// With the default limit the second attempt would have to wait about 200 ms for the rate
// limiter, past the deadline, and the client would stop after the first one, see
// TestRetryLimiterWaitPastDeadlineReportsResponse. Without a limit nothing holds the attempts.
func TestRetryDoesNotWaitWithoutRateLimit(t *testing.T) {
	var hits atomic.Int32
	api := newTestAPIWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	api.SetRateLimit(0)
	api.SetMaxRetries(3)
	api.SetRetrySleep(0)

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	var apiErr *APIError
	if _, err := api.ListDomainsContext(ctx, nil); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("Expected the 500 of the API but got %v", err)
	}

	if hits.Load() != 3 {
		t.Errorf("Expected all 3 attempts but got %d", hits.Load())
	}
}
