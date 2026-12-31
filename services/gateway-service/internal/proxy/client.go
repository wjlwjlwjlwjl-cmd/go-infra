package proxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// BuildURL 拼出下游完整 URL。
func BuildURL(ip string, port int, strippedPath string) string {
	return fmt.Sprintf("http://%s:%d%s", ip, port, strippedPath)
}

// Forward 构造下游请求并透传响应，uid 会作为 X-User-Id 注入。
func (c *Client) Forward(ctx context.Context, method, targetURL string, body io.Reader, contentLength int64, header http.Header, uid string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return nil, err
	}
	req.ContentLength = contentLength
	copyHeaders(req.Header, header)
	req.Header.Del("X-User-Id")
	if uid != "" {
		req.Header.Set("X-User-Id", uid)
	}
	return c.httpClient.Do(req)
}

func copyHeaders(dst, src http.Header) {
	hop := map[string]struct{}{
		"Connection": {}, "Keep-Alive": {}, "Proxy-Authenticate": {},
		"Proxy-Authorization": {}, "Te": {}, "Trailer": {},
		"Transfer-Encoding": {}, "Upgrade": {},
	}
	for k, vv := range src {
		if _, skip := hop[http.CanonicalHeaderKey(k)]; skip {
			continue
		}
		if strings.EqualFold(k, "X-User-Id") {
			continue
		}
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}
