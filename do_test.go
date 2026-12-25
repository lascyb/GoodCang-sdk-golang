package goodcang

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDoSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("app-token") != "tok" || r.Header.Get("app-key") != "key" {
			t.Errorf("missing auth headers: %v", r.Header)
		}
		if r.URL.Path != "/public_open/order/get_order_list" {
			t.Errorf("path %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"page":1`) {
			t.Errorf("body %s", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ask": "Success", "message": "ok", "count": 0, "data": []any{},
		})
	}))
	defer srv.Close()

	c, err := NewClient("tok", "key", WithBaseURL(srv.URL), WithMaxNetworkRetries(0), WithMaxRateLimitRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	var resp map[string]any
	if err := c.Do(context.Background(), "/public_open/order/get_order_list", map[string]any{"page": 1}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp["ask"] != "Success" {
		t.Fatalf("resp %#v", resp)
	}
}

func TestDoBizError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ask": "Failure", "message": "bad", "errCode": "E1",
		})
	}))
	defer srv.Close()

	c, err := NewClient("tok", "key", WithBaseURL(srv.URL), WithMaxNetworkRetries(0), WithMaxRateLimitRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	err = c.Do(context.Background(), "/x", map[string]any{}, nil)
	var be *BizError
	if err == nil || !asBiz(err, &be) {
		t.Fatalf("want BizError, got %v", err)
	}
	if be.Ask != "Failure" || be.ErrCode != "E1" {
		t.Fatalf("%+v", be)
	}
}

func asBiz(err error, target **BizError) bool {
	if e, ok := err.(*BizError); ok {
		*target = e
		return true
	}
	return false
}

func TestDoRawAuthHeadersWithCustomHTTPClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("app-token") != "tok" || r.Header.Get("app-key") != "key" {
			t.Errorf("missing auth headers: %v", r.Header)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"ask":"Success"}`)
	}))
	defer srv.Close()

	hc := &http.Client{Transport: srv.Client().Transport}
	c, err := NewClient("tok", "key", WithBaseURL(srv.URL), WithHTTPClient(hc))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.DoRaw(context.Background(), "/public_open/inventory/get_product_inventory", []byte(`{"page":1}`)); err != nil {
		t.Fatal(err)
	}
}

func TestDoAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadRequest)
	}))
	defer srv.Close()

	c, err := NewClient("tok", "key", WithBaseURL(srv.URL), WithMaxNetworkRetries(0), WithMaxRateLimitRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	err = c.Do(context.Background(), "/x", nil, nil)
	var ae *APIError
	if err == nil {
		t.Fatal("expected error")
	}
	if e, ok := err.(*APIError); !ok || e.StatusCode != 400 {
		t.Fatalf("want APIError 400, got %v", err)
	} else {
		ae = e
	}
	_ = ae
}
