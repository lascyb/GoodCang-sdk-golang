package goodcang

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"
)

// retryTransport 注入鉴权头，并对 403/429（限流）与网络错误重试。
type retryTransport struct {
	parent              http.RoundTripper
	appToken            string
	appKey              string
	userAgent           string
	maxRateLimitRetries int
	maxNetworkRetries   int
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	requestID := newRequestID()
	rateLimitAttempts := 0
	networkAttempts := 0

	req.Header.Set("app-token", t.appToken)
	req.Header.Set("app-key", t.appKey)
	req.Header.Set("Accept", "application/json")
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if t.userAgent != "" && req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", t.userAgent)
	}

	parent := t.parent
	if parent == nil {
		parent = http.DefaultTransport
	}

	for {
		if err := req.Context().Err(); err != nil {
			return nil, fmt.Errorf("goodcang[%s]: context done: %w", requestID, err)
		}
		reqClone := req.Clone(req.Context())
		if reqClone.GetBody != nil {
			if reqClone.Body != nil {
				_ = reqClone.Body.Close()
			}
			rc, err := reqClone.GetBody()
			if err != nil {
				return nil, fmt.Errorf("goodcang[%s]: rebuild body: %w", requestID, err)
			}
			reqClone.Body = rc
		}
		resp, err := parent.RoundTrip(reqClone)
		if err != nil {
			if networkAttempts >= t.maxNetworkRetries {
				return nil, fmt.Errorf("goodcang[%s]: network error after %d retries: %w", requestID, networkAttempts, err)
			}
			networkAttempts++
			time.Sleep(exponentialBackoff(networkAttempts, time.Minute))
			continue
		}
		switch resp.StatusCode {
		case http.StatusOK:
			return resp, nil
		case http.StatusForbidden, http.StatusTooManyRequests:
			if rateLimitAttempts >= t.maxRateLimitRetries {
				return resp, nil
			}
			resp.Body.Close()
			wait := waitRetryAfter(resp.Header.Get("Retry-After"), rateLimitAttempts)
			time.Sleep(wait)
			rateLimitAttempts++
			continue
		default:
			return resp, nil
		}
	}
}

func newRequestID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
