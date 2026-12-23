package jinghui

import (
	"net/http"
	"time"
)

// Option 配置 Client。
type Option func(*Client)

// WithBaseURL 设置网关地址，默认 BaseURLProd。
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// WithSysNumber 设置系统标识码，默认 JH-SASS。
func WithSysNumber(sysNumber string) Option {
	return func(c *Client) { c.sysNumber = sysNumber }
}

// WithHTTPClient 替换底层 http.Client。传 nil 时忽略。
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

// WithUserAgent 设置 User-Agent，默认 jinghui-sdk-golang。
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}
