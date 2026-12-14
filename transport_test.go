package goodcang

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryTransportRetries429(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n <= 2 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"code":429,"message":"访问过快"}`)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `ok`)
	}))
	t.Cleanup(srv.Close)

	tr := &retryTransport{
		parent:              srv.Client().Transport,
		appToken:            "t",
		appKey:              "k",
		maxRateLimitRetries: 5,
		maxNetworkRetries:   0,
	}
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/x", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	if hits.Load() != 3 {
		t.Fatalf("hits=%d want 3", hits.Load())
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("retry too slow: %s", time.Since(start))
	}
}

func TestRetryTransportRetries403(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `ok`)
	}))
	t.Cleanup(srv.Close)

	tr := &retryTransport{
		parent:              srv.Client().Transport,
		appToken:            "t",
		appKey:              "k",
		maxRateLimitRetries: 5,
	}
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || hits.Load() != 2 {
		t.Fatalf("status=%d hits=%d", resp.StatusCode, hits.Load())
	}
}

func TestRetryTransportBodyReadableAfterRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"ask":"Success"}`)
	}))
	t.Cleanup(srv.Close)

	tr := &retryTransport{
		parent:              srv.Client().Transport,
		appToken:            "t",
		appKey:              "k",
		maxRateLimitRetries: 0,
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if string(raw) != `{"ask":"Success"}` {
		t.Fatalf("body %s", raw)
	}
}

func TestDoReadsBodyWithClientTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"ask":"Success","data":[]}`)
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient("tok", "key", WithBaseURL(srv.URL), WithTimeout(time.Minute),
		WithMaxNetworkRetries(0), WithMaxRateLimitRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	var resp map[string]any
	if err := c.Do(context.Background(), "/x", map[string]any{}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp["ask"] != "Success" {
		t.Fatalf("%#v", resp)
	}
}

func TestRetryTransportDeadlineDoesNotAbort429Backoff(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `ok`)
	}))
	t.Cleanup(srv.Close)

	tr := &retryTransport{
		parent:              srv.Client().Transport,
		appToken:            "t",
		appKey:              "k",
		maxRateLimitRetries: 5,
	}
	// 短 deadline：若退避仍绑定 req.Context()，等 1s 后会直接失败。
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || hits.Load() != 2 {
		t.Fatalf("status=%d hits=%d", resp.StatusCode, hits.Load())
	}
}
