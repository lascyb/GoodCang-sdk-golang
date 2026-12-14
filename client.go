// Package goodcang 是谷仓开放平台的 Go 基础 SDK。
//
// 协议参考：https://uat-open-oms.eminxing.com/docs_api/api_auth
//
// 本包只封装鉴权头、BaseURL 与 Do/DoRaw；各业务接口 path 与字段由调用方按官方文档自行组织。
package goodcang

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// BaseURLProd 生产环境。
	BaseURLProd = "https://oms.goodcang.net"
	// BaseURLSandbox 沙盒 / UAT 环境。
	BaseURLSandbox = "https://uat-oms.eminxing.com"

	defaultUserAgent = "goodcang-sdk-golang"
	defaultTimeout   = 5 * time.Minute
)

// Client 谷仓开放平台客户端，可并发使用。
type Client struct {
	mu sync.RWMutex

	appToken            string
	appKey              string
	baseURL             string
	httpClient          *http.Client
	userAgent           string
	maxRateLimitRetries int
	maxNetworkRetries   int
}

// NewClient 创建客户端。appToken、appKey 见谷仓开放平台控制台。
//
// 默认生产 BaseURL；沙盒用 WithBaseURL(BaseURLSandbox)。
func NewClient(appToken, appKey string, opts ...Option) (*Client, error) {
	if appToken == "" || appKey == "" {
		return nil, ErrMissingCredential
	}
	c := &Client{
		appToken:            appToken,
		appKey:              appKey,
		baseURL:             BaseURLProd,
		httpClient:          &http.Client{Timeout: defaultTimeout},
		userAgent:           defaultUserAgent,
		maxRateLimitRetries: 5,
		maxNetworkRetries:   5,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.baseURL == "" {
		return nil, fmt.Errorf("goodcang: base url is empty")
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: defaultTimeout}
	}
	if c.httpClient.Transport == nil {
		c.httpClient.Transport = &retryTransport{
			parent:              http.DefaultTransport,
			appToken:            c.appToken,
			appKey:              c.appKey,
			userAgent:           c.userAgent,
			maxRateLimitRetries: c.maxRateLimitRetries,
			maxNetworkRetries:   c.maxNetworkRetries,
		}
	}
	return c, nil
}
