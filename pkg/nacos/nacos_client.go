package nacos

import (
	"log"

	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

// 这里穿内网ip即可，172.18.0.1
type NacosClient struct {
	Cli naming_client.INamingClient // 服务发现客户端
}

// 初始化服务发现客户端
// @param namespaceId 命名空间ID
// @param timeoutMs 超时时间
// @param notLoadCacheAtStart 是否不加载缓存
// @param username 用户名
// @param password 密码
// @param ipAddr 内网ip
// @param port 端口
// @param logLevel 日志级别（建议设置 "warn"）
func (n *NacosClient) Init(namespaceId string, timeoutMs uint64, notLoadCacheAtStart bool,
	username string, password string, logLevel string, ipAddr string, port uint64) error {

	client_config := constant.ClientConfig{
		NamespaceId:         namespaceId,
		TimeoutMs:           timeoutMs,
		NotLoadCacheAtStart: notLoadCacheAtStart,
		Username:            username,
		Password:            password,
		LogLevel:            logLevel,
	}

	server_configs := []constant.ServerConfig{
		{
			IpAddr: ipAddr,
			Port:   port,
		},
	}

	cli, err := clients.CreateNamingClient(map[string]interface{}{
		"serverConfigs": server_configs,
		"clientConfig":  client_config,
	})

	if err != nil {
		log.Fatalf("服务发现客户端初始失败: %v", err)
		return err
	}

	n.Cli = cli

	return err
}

// 注册实例
// @param ip 内网ip
// @param port 端口
// @param serviceName 服务名称
// @param weight 权重
// @param ephemeral 是否是临时实例
// @return 是否成功
// @return 错误信息
func (n *NacosClient) RegisterInstance(ip string, port uint64, serviceName string,
	weight float64, ephemeral bool) (bool, error) {
	success, err := n.Cli.RegisterInstance(
		vo.RegisterInstanceParam{
			Ip:          ip,
			Port:        port,
			ServiceName: serviceName,
			Weight:      weight,
			Ephemeral:   ephemeral,
		},
	)

	if err != nil {
		return false, err
	}

	return success, nil
}
