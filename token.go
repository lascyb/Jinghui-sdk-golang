package jinghui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (c *Client) getToken(ctx context.Context, force bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !force && c.token != "" && time.Now().Before(c.tokenExp) {
		return c.token, nil
	}
	tok, err := c.fetchToken(ctx)
	if err != nil {
		return "", err
	}
	c.token = tok
	c.tokenExp = time.Now().Add(tokenTTL - tokenSkew)
	return tok, nil
}

func (c *Client) fetchToken(ctx context.Context) (string, error) {
	u, err := url.Parse(c.baseURL + "/token/generate")
	if err != nil {
		return "", fmt.Errorf("jinghui: token url: %w", err)
	}
	q := u.Query()
	q.Set("clientId", c.clientID)
	q.Set("secret", c.secret)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("jinghui: build token request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("jinghui: token request: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("jinghui: read token: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &TokenError{StatusCode: resp.StatusCode, Body: raw}
	}
	tok, err := parseToken(raw)
	if err != nil {
		return "", err
	}
	return tok, nil
}

func parseToken(raw []byte) (string, error) {
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return "", &TokenError{Body: raw, Message: "empty token response"}
	}
	unquoted := strings.Trim(s, `"`)
	if looksLikeJWT(unquoted) {
		return unquoted, nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", &TokenError{Body: raw, Message: "unrecognized token response"}
	}
	if tok := tokenFromValue(v); tok != "" {
		return tok, nil
	}
	return "", &TokenError{Body: raw, Message: "token not found in response"}
}

func tokenFromValue(v any) string {
	switch t := v.(type) {
	case string:
		s := strings.TrimSpace(t)
		if s != "" {
			return s
		}
	case map[string]any:
		for _, key := range []string{"token", "access_token", "accessToken", "data"} {
			if tok := tokenFromValue(t[key]); tok != "" {
				return tok
			}
		}
	}
	return ""
}

func looksLikeJWT(s string) bool {
	s = strings.TrimSpace(s)
	return strings.Count(s, ".") == 2 && !strings.ContainsAny(s, " \n\t{}")
}
