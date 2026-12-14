package goodcang

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingCredential app-token 或 app-key 为空。
	ErrMissingCredential = errors.New("goodcang: app-token and app-key are required")
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("goodcang: http status %d: %s", e.StatusCode, e.Body)
}

// BizError 业务应答失败（ask 存在且不为 Success）。
type BizError struct {
	Ask     string
	Message string
	ErrCode string
	Body    []byte
}

func (e *BizError) Error() string {
	if e.ErrCode != "" {
		return fmt.Sprintf("goodcang: ask %s errCode %s: %s", e.Ask, e.ErrCode, e.Message)
	}
	return fmt.Sprintf("goodcang: ask %s: %s", e.Ask, e.Message)
}
