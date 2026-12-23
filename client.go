// Package jinghui 是鲸汇 ERP OpenAPI 的 Go 基础 SDK。
//
// 本包封装 token、签名、公共 body 字段与 Do/DoRaw；各业务接口 path 与字段由调用方按官方文档自行组织。
package jinghui

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// BaseURLProd 生产环境。
	BaseURLProd = "https://data.bwhalesoft.com"
	// DefaultSysNumber SaaS 系统标识码。
	DefaultSysNumber = "JH-SASS"

	defaultUserAgent = "jinghui-sdk-golang"
	defaultTimeout   = 5 * time.Minute
	tokenSkew        = time.Hour
	tokenTTL         = 24 * time.Hour
)

// Client 鲸汇 OpenAPI 客户端，可并发使用。
type Client struct {
	mu sync.Mutex

	clientID   string
	secret     string
	userKey    string
	sysNumber  string
	sign       string
	baseURL    string
	httpClient *http.Client
	userAgent  string

	token    string
	tokenExp time.Time
}

// NewClient 创建客户端。clientId、secret、userKey 见鲸汇用户中心 API 授权。
func NewClient(clientID, secret, userKey string, opts ...Option) (*Client, error) {
	if clientID == "" || secret == "" || userKey == "" {
		return nil, ErrMissingCredential
	}
	c := &Client{
		clientID:   clientID,
		secret:     secret,
		userKey:    userKey,
		sysNumber:  DefaultSysNumber,
		sign:       Sign(clientID, secret),
		baseURL:    BaseURLProd,
		httpClient: &http.Client{Timeout: defaultTimeout},
		userAgent:  defaultUserAgent,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.baseURL == "" {
		return nil, fmt.Errorf("jinghui: base url is empty")
	}
	if c.sysNumber == "" {
		c.sysNumber = DefaultSysNumber
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return c, nil
}

// UserKey 返回配置的 user_key。
func (c *Client) UserKey() string {
	return c.userKey
}

// SysNumber 返回配置的系统标识码。
func (c *Client) SysNumber() string {
	return c.sysNumber
}

// SignValue 返回当前账号签名。
func (c *Client) SignValue() string {
	return c.sign
}
