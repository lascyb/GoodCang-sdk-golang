package goodcang

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// envelope 用于探测业务 ask 字段；不强制所有接口都有 ask。
type envelope struct {
	Ask     string `json:"ask"`
	Message string `json:"message"`
	ErrCode string `json:"errCode"`
}

// Do 调用接口。path 为文档中的路径，如 /public_open/order/get_order_list。
//
// req 为 []byte、string 或 json.RawMessage 时原样作为 body，其他类型经 json.Marshal 编码。
// resp 不为 nil 时把响应 JSON 解码到 resp。
// 若响应含 ask 且不为 Success，返回 *BizError（仍会先尝试解码到 resp）。
func (c *Client) Do(ctx context.Context, path string, req, resp any) error {
	body, err := marshalBody(req)
	if err != nil {
		return err
	}
	raw, err := c.DoRaw(ctx, path, body)
	if err != nil {
		return err
	}
	if resp != nil {
		if err := json.Unmarshal(raw, resp); err != nil {
			return fmt.Errorf("goodcang: decode response: %w", err)
		}
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err == nil && env.Ask != "" && !strings.EqualFold(env.Ask, "Success") {
		return &BizError{Ask: env.Ask, Message: env.Message, ErrCode: env.ErrCode, Body: raw}
	}
	return nil
}

// DoRaw 以原始 JSON body 调用接口，返回原始响应体。
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error) {
	c.mu.RLock()
	appToken := c.appToken
	appKey := c.appKey
	baseURL := c.baseURL
	httpClient := c.httpClient
	userAgent := c.userAgent
	c.mu.RUnlock()

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if body == nil {
		body = []byte("{}")
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("goodcang: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("app-token", appToken)
	httpReq.Header.Set("app-key", appKey)
	httpReq.Header.Set("User-Agent", userAgent)
	httpReq.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}

	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("goodcang: send request: %w", err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("goodcang: read response: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: httpResp.StatusCode, Body: raw}
	}
	return raw, nil
}

func marshalBody(req any) ([]byte, error) {
	switch v := req.(type) {
	case nil:
		return []byte("{}"), nil
	case []byte:
		if len(v) == 0 {
			return []byte("{}"), nil
		}
		return v, nil
	case json.RawMessage:
		if len(v) == 0 {
			return []byte("{}"), nil
		}
		return v, nil
	case string:
		if v == "" {
			return []byte("{}"), nil
		}
		return []byte(v), nil
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("goodcang: encode request: %w", err)
	}
	return b, nil
}
