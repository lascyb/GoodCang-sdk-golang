# GoodCang-sdk-golang

谷仓开放平台 Go 基础 SDK。负责鉴权请求头、环境域名与 HTTP 调用；各接口业务字段按官方文档自行组织。

协议依据：[谷仓开放平台 — 鉴权](https://uat-open-oms.eminxing.com/docs_api/api_auth)

## 安装

```shell
go get github.com/lascyb/GoodCang-sdk-golang
```

要求 Go 1.21 及以上，无第三方依赖。

## 快速开始

```go
package main

import (
	"context"
	"log"

	goodcang "github.com/lascyb/GoodCang-sdk-golang"
)

func main() {
	client, err := goodcang.NewClient("yourAppToken", "yourAppKey",
		goodcang.WithBaseURL(goodcang.BaseURLProd),
	)
	if err != nil {
		log.Fatal(err)
	}

	var resp map[string]any
	if err := client.Do(context.Background(),
		"/public_open/order/get_order_list",
		map[string]any{"page": 1, "pageSize": 20},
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
func NewClient(appToken, appKey string, opts ...Option) (*Client, error)
```

| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `WithBaseURL(url)` | 网关地址 | `BaseURLProd` |
| `WithHTTPClient(hc)` | 替换底层 `*http.Client` | 超时 5 分钟 + 鉴权重试 Transport |
| `WithTimeout(d)` | 单次尝试超时（不含 403/429 退避等待） | 5 分钟 |
| `WithUserAgent(ua)` | User-Agent | `goodcang-sdk-golang` |
| `WithMaxRateLimitRetries(n)` | HTTP 403/429（限流）最大重试 | 5 |
| `WithMaxNetworkRetries(n)` | 网络错误最大重试 | 5 |

### 环境域名

| 常量 | 地址 |
| --- | --- |
| `BaseURLProd` | `https://oms.goodcang.net` |
| `BaseURLSandbox` | `https://uat-oms.eminxing.com` |

## 请求约定

默认 `POST`，`Content-Type: application/json`。SDK 自动设置：

| 请求头 | 说明 |
| --- | --- |
| `app-token` | 应用 Token |
| `app-key` | 应用 Key |

本 SDK **不**封装具体业务接口方法；path 与 body 见官方 `docs_api`。

## Do / DoRaw

```go
func (c *Client) Do(ctx context.Context, path string, req, resp any) error
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error)
```

- `path`：文档中的调用路径，如 `/public_open/order/get_order_list`
- `req`：`nil` / `[]byte` / `string` / `json.RawMessage` 或任意可 `json.Marshal` 的值
- `DoRaw` 写入 `app-token` / `app-key`；默认 Transport 重试时也会带上这两个头
- 若响应 JSON 含 `ask` 且不为 `Success`，`Do` 返回 `*BizError`

## 错误类型

| 错误 | 含义 |
| --- | --- |
| `ErrMissingCredential` | `app-token` 或 `app-key` 为空 |
| `*APIError` | HTTP 非 2xx |
| `*BizError` | 业务 `ask != Success` |

## 常用查询路径示例

| 说明 | path |
| --- | --- |
| 入库单列表 | `/public_open/inbound_order/get_grn_list` |
| 入库单详情 | `/public_open/inbound_order/get_grn_detail` |
| 出库单列表 | `/public_open/order/get_order_list` |
| 库存 | `/public_open/inventory/get_product_inventory` |
| 库龄 | `/public_open/inventory/inventory_age_list` |
| 费用流水 | `/public_open/finance/cost_flow_list` |

## License

Apache License 2.0
