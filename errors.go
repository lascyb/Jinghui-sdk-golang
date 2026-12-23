package jinghui

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingCredential clientId、secret 或 user_key 为空。
	ErrMissingCredential = errors.New("jinghui: clientId, secret and userKey are required")
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jinghui: http status %d: %s", e.StatusCode, e.Body)
}

// TokenError 获取访问 token 失败。
type TokenError struct {
	StatusCode int
	Body       []byte
	Message    string
}

func (e *TokenError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("jinghui: token: %s", e.Message)
	}
	return fmt.Sprintf("jinghui: token http status %d: %s", e.StatusCode, e.Body)
}
