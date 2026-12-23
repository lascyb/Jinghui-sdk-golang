# Jinghui-sdk-golang

鲸汇 ERP OpenAPI Go 基础 SDK。负责换 token、计算 sign、写入公共 body 字段与 HTTP 调用；各接口业务字段按官方文档自行组织。

协议依据：鲸汇 ERP OpenAPI（`https://data.bwhalesoft.com`）

## 安装

```shell
go get github.com/lascyb/Jinghui-sdk-golang
```

要求 Go 1.21 及以上，无第三方依赖。

## 快速开始

```go
package main

import (
	"context"
	"log"

	jinghui "github.com/lascyb/Jinghui-sdk-golang"
)

func main() {
	client, err := jinghui.NewClient("yourClientId", "yourSecret", "yourUserKey")
	if err != nil {
		log.Fatal(err)
	}

	var resp map[string]any
	if err := client.Do(context.Background(),
		"/api/getOrderList",
		map[string]any{"page_num": "1", "page_size": "100", "update_time_start": "2026-12-01 00:00:00", "update_time_end": "2026-12-02 00:00:00"},
		&resp,
	); err != nil {
		log.Fatal(err)
	}
	log.Println(resp)
}
```

`Client` 可并发使用，建议全局复用一个实例。

## NewClient 与选项

```go
func NewClient(clientID, secret, userKey string, opts ...Option) (*Client, error)
```

| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `WithBaseURL(url)` | 网关地址 | `BaseURLProd` |
| `WithSysNumber(s)` | 系统标识码 | `JH-SASS` |
| `WithHTTPClient(hc)` | 替换底层 `*http.Client` | 超时 5 分钟 |
| `WithTimeout(d)` | 单次请求超时 | 5 分钟 |
| `WithUserAgent(ua)` | User-Agent | `jinghui-sdk-golang` |

## 请求约定

- `GET /token/generate?clientId=&secret=` 换 token，SDK 内缓存，过期前刷新；业务请求 401 时强制刷新一次
- `sign` = `SHA256(clientId:secret)` 小写十六进制
- 业务请求默认 `POST`，`Content-Type: application/json`
- Header `Authorization` 为 token 原文
- SDK 覆盖写入 body：`sys_number`、`user_key`、`sign`

## Do / DoRaw

```go
func (c *Client) Do(ctx context.Context, path string, req, resp any) error
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error)
```

## 常用查询路径

| 说明 | path |
| --- | --- |
| 健康检查 | `/api/health` |
| 订单列表 | `/api/getOrderList` |

## License

Apache License 2.0
