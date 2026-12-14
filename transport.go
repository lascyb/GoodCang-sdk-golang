package goodcang

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// retryTransport 注入鉴权头，并对 403/429（限流）与网络错误重试。
//
// http.Client.Timeout 只约束单次 RoundTrip 尝试，不含限流/网络退避等待，
// 避免 Sleep 把 deadline 耗尽后重试直接 context deadline exceeded。
// 调用方显式 cancel 仍会中断等待与后续尝试。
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

	attemptTimeout := defaultTimeout
	if dl, ok := req.Context().Deadline(); ok {
		if rem := time.Until(dl); rem > 0 {
			attemptTimeout = rem
		}
	}
	base, stop := detachKeepCancel(req.Context())
	defer stop()

	for {
		if err := base.Err(); err != nil {
			return nil, fmt.Errorf("goodcang[%s]: context done: %w", requestID, err)
		}
		attemptCtx, cancel := context.WithTimeout(base, attemptTimeout)
		reqClone := req.Clone(attemptCtx)
		if reqClone.GetBody != nil {
			if reqClone.Body != nil {
				_ = reqClone.Body.Close()
			}
			rc, err := reqClone.GetBody()
			if err != nil {
				cancel()
				return nil, fmt.Errorf("goodcang[%s]: rebuild body: %w", requestID, err)
			}
			reqClone.Body = rc
		}
		resp, err := parent.RoundTrip(reqClone)
		cancel()
		if err != nil {
			if networkAttempts >= t.maxNetworkRetries {
				return nil, fmt.Errorf("goodcang[%s]: network error after %d retries: %w", requestID, networkAttempts, err)
			}
			networkAttempts++
			if err := sleepCancelable(base, exponentialBackoff(networkAttempts, time.Minute)); err != nil {
				return nil, fmt.Errorf("goodcang[%s]: context done: %w", requestID, err)
			}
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
			rateLimitAttempts++
			if err := sleepCancelable(base, wait); err != nil {
				return nil, fmt.Errorf("goodcang[%s]: context done: %w", requestID, err)
			}
			continue
		default:
			return resp, nil
		}
	}
}

// detachKeepCancel 去掉 parent 的 deadline（避免限流等待被 Client.Timeout 吃掉），
// 但仍把显式 cancel 传导下来。
func detachKeepCancel(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(parent))
	stop := context.AfterFunc(parent, func() {
		if errors.Is(parent.Err(), context.Canceled) {
			cancel()
		}
	})
	return ctx, func() {
		stop()
		cancel()
	}
}

func sleepCancelable(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func newRequestID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
