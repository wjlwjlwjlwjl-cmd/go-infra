package proxy

import (
	"fmt"
	"go-infra/pkg/constants"
	"go-infra/pkg/nacos"
	"go-infra/services/gateway-service/internal/common"
	"go-infra/services/gateway-service/internal/config"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Proxy struct {
	route_map   map[string]string
	nacos_cli   *nacos.NacosClient
	http_client *Client
}

// 初始化
func (p *Proxy) Init(routes []config.RouteConfigItem, nacos_cli *nacos.NacosClient) {
	p.route_map = make(map[string]string)
	for _, route := range routes {
		p.route_map[route.Prefix] = route.Service
	}
	p.nacos_cli = nacos_cli
	p.http_client = NewClient()
}

// 反向代理请求
func (p *Proxy) Forward(c *gin.Context) {
	raw_path := c.Request.URL.Path
	svc_name := p.getServiceName(raw_path)
	if svc_name == "" {
		c.JSON(http.StatusNotFound, common.Response{
			Code:   constants.RESOURCE_NOT_FOUND,
			ErrMsg: constants.GetErrMsg(constants.RESOURCE_NOT_FOUND),
		})
		return
	}

	instance, err := p.nacos_cli.GetInstances(svc_name)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, common.Response{
			Code:   constants.SERVICE_UNAVAILABLE,
			ErrMsg: constants.GetErrMsg(constants.SERVICE_UNAVAILABLE),
		})
		return
	}
	port := int(instance.Port)
	ip := instance.Ip
	prefix := firstSegment(raw_path)
	stripped_path := stripServicePrefix(raw_path, prefix)
	slog.Info("forward request", "svc_name", svc_name, "ip", ip, "port", port, "prefix", prefix, "stripped_path", stripped_path)

	url := BuildURL(ip, port, stripped_path)

	uid := ""
	if v, ok := c.Get("user_id"); ok {
		uid = fmt.Sprint(v)
	}

	resp, err := p.http_client.Forward(
		c.Request.Context(),
		c.Request.Method,
		url,
		c.Request.Body,
		c.Request.ContentLength,
		c.Request.Header,
		uid,
	)
	if err != nil {
		c.JSON(http.StatusBadGateway, common.Response{
			Code:   constants.BAD_GATEWAY,
			ErrMsg: constants.GetErrMsg(constants.BAD_GATEWAY),
		})
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			c.Writer.Header().Add(k, v)
		}
	}
	c.Status(resp.StatusCode)
	io.Copy(c.Writer, resp.Body)
}

// 获取路径的第一个 segment
func firstSegment(path string) string {
	path = strings.TrimPrefix(path, "/")
	if i := strings.IndexByte(path, '/'); i >= 0 {
		return path[:i]
	}
	return path
}

// 获取服务名，根据路径的第一个 segment 获取
func (p *Proxy) getServiceName(path string) string {
	segment := firstSegment(path)
	return p.route_map[segment]
}

// 去掉服务前缀
func stripServicePrefix(requestURI, svcName string) string {
	prefix := "/" + svcName
	path, query, hasQuery := strings.Cut(requestURI, "?")

	var rest string
	switch {
	case path == prefix:
		rest = "/"
	case strings.HasPrefix(path, prefix+"/"):
		rest = path[len(prefix):]
	default:
		rest = path // 不匹配则原样返回
	}

	if hasQuery {
		return rest + "?" + query
	}
	return rest
}
