package jinghui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Do 调用业务接口。path 为文档中的路径，如 /api/getOrderList。
//
// req 为 []byte、string 或 json.RawMessage 时原样作为 body，其他类型经 json.Marshal 编码。
// SDK 会覆盖写入 sys_number、user_key、sign，并设置 Authorization。
// resp 不为 nil 时把响应 JSON 解码到 resp。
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
			return fmt.Errorf("jinghui: decode response: %w", err)
		}
	}
	return nil
}

// DoRaw 以原始 JSON body 调用接口，返回原始响应体。
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error) {
	raw, status, err := c.doOnce(ctx, path, body, false)
	if err != nil {
		return nil, err
	}
	if status == http.StatusUnauthorized {
		raw, status, err = c.doOnce(ctx, path, body, true)
		if err != nil {
			return nil, err
		}
	}
	if status < 200 || status >= 300 {
		return nil, &APIError{StatusCode: status, Body: raw}
	}
	return raw, nil
}

func (c *Client) doOnce(ctx context.Context, path string, body []byte, forceToken bool) ([]byte, int, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	injected, err := c.injectBody(body)
	if err != nil {
		return nil, 0, err
	}
	tok, err := c.getToken(ctx, forceToken)
	if err != nil {
		return nil, 0, err
	}

	c.mu.Lock()
	baseURL := c.baseURL
	httpClient := c.httpClient
	userAgent := c.userAgent
	c.mu.Unlock()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, bytes.NewReader(injected))
	if err != nil {
		return nil, 0, fmt.Errorf("jinghui: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", tok)
	httpReq.Header.Set("User-Agent", userAgent)
	httpReq.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(injected)), nil
	}

	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("jinghui: send request: %w", err)
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("jinghui: read response: %w", err)
	}
	return raw, httpResp.StatusCode, nil
}

func (c *Client) injectBody(body []byte) ([]byte, error) {
	body = jsonBodyOrEmpty(body)
	// 用 RawMessage 保留业务字段原值，避免大整数丢精度。
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("jinghui: body must be JSON object: %w", err)
	}
	if m == nil {
		m = map[string]json.RawMessage{}
	}
	for k, v := range map[string]string{"sys_number": c.sysNumber, "user_key": c.userKey, "sign": c.sign} {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("jinghui: encode %s: %w", k, err)
		}
		m[k] = b
	}
	out, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("jinghui: encode body: %w", err)
	}
	return out, nil
}

func marshalBody(req any) ([]byte, error) {
	switch v := req.(type) {
	case nil:
		return []byte("{}"), nil
	case []byte:
		return jsonBodyOrEmpty(v), nil
	case json.RawMessage:
		return jsonBodyOrEmpty(v), nil
	case string:
		if v == "" {
			return []byte("{}"), nil
		}
		return []byte(v), nil
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("jinghui: encode request: %w", err)
	}
	return b, nil
}

func jsonBodyOrEmpty(body []byte) []byte {
	if len(body) == 0 {
		return []byte("{}")
	}
	return body
}
