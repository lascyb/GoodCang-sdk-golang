package goodcang

import (
	"net/http"
	"time"
)

// Option 配置 Client。
type Option func(*Client)

// WithBaseURL 设置网关地址，如 BaseURLProd、BaseURLSandbox。
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// WithHTTPClient 替换底层 http.Client。传 nil 时忽略。
// 注意：传入的 Client 不会自动带上鉴权与重试 Transport；一般改用 WithTimeout。
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTimeout 设置请求超时。会复制当前 http.Client，不修改调用方传入的实例。
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		hc := *c.httpClient
		hc.Timeout = d
		c.httpClient = &hc
	}
}

// WithUserAgent 设置 User-Agent，默认 goodcang-sdk-golang。
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// WithMaxRateLimitRetries 设置 HTTP 403/429（限流）的最大重试次数，默认 5。
func WithMaxRateLimitRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxRateLimitRetries = n
		}
	}
}

// WithMaxNetworkRetries 设置网络错误的最大重试次数，默认 5。
func WithMaxNetworkRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxNetworkRetries = n
		}
	}
}
