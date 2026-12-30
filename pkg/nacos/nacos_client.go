package nacos

import (
	"errors"
	"log"
	"sync"

	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/model"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

type ServiceInstance struct {
	Port   uint64  `json:"port"`
	Ip     string  `json:"ip"`
	Weight float64 `json:"weight"`
}

// 这里传内网ip即可，172.18.0.1
type NacosClient struct {
	Cli naming_client.INamingClient // 服务发现客户端

	// 这两个字段配合本地缓存使用，但是现在服务发现不使用本地缓存
	instances map[string][]ServiceInstance // 服务实例列表
	lock      sync.RWMutex                 // 改动节点列表时使用
}

// 初始化服务发现客户端
// @param namespaceId 命名空间ID
// @param timeoutMs 超时时间
// @param username 用户名
// @param password 密码
// @param ipAddr nacos server ip
// @param port 端口
// @param logLevel 日志级别（建议设置 "warn"）
func (n *NacosClient) Init(namespaceId string, timeoutMs uint64, username string,
	password string, logLevel string, ip string, port uint64) error {

	client_config := constant.ClientConfig{
		NamespaceId:          namespaceId,
		TimeoutMs:            timeoutMs,
		UpdateCacheWhenEmpty: true, // 这里需要开启，否则当节点列表为空时，不会更新节点列表，导致脏节点
		NotLoadCacheAtStart:  true,
		Username:             username,
		Password:             password,
		LogLevel:             logLevel,
	}

	server_configs := []constant.ServerConfig{
		{
			IpAddr: ip,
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
			Enable:      true, // 不开启或省略这个字段，等价于注册了一个禁用实例
			Healthy:     true,
		},
	)

	if err != nil {
		return false, err
	}

	return success, nil
}

// 注销实例，需要和注册实例时的配置相同
// @param ip 内网ip
// @param port 端口
// @param serviceName 服务名称
// @param ephemeral 是否是临时实例
// @return 是否成功
// @return 错误信息
func (n *NacosClient) DeregisterInstance(ip string, port uint64, serviceName string,
	ephemeral bool) (bool, error) {
	success, err := n.Cli.DeregisterInstance(vo.DeregisterInstanceParam{
		Ip:          ip,
		Port:        port,
		ServiceName: serviceName,
		Ephemeral:   ephemeral,
	})
	if err != nil {
		return false, err
	}

	return success, nil
}

// 根据注册时的权重，随机返回一个健康节点（加权随机）
// @param serviceName 服务名称
// @return 服务实例列表
// @return 错误信息
func (n *NacosClient) GetInstances(serviceName string) (ServiceInstance, error) {
	// 实例必须满足的条件：health=true,enable=true and weight>0
	instance, err := n.Cli.SelectOneHealthyInstance(vo.SelectOneHealthInstanceParam{
		ServiceName: serviceName,
	})
	if err != nil {
		return ServiceInstance{}, err
	}
	if instance == nil {
		return ServiceInstance{}, errors.New("no healthy instance found")
	}
	return ServiceInstance{
		Port:   instance.Port,
		Ip:     instance.Ip,
		Weight: instance.Weight,
	}, nil
}

// 获取服务实例列表（只获取可使用的健康节点，应只在服务启动时调用一次）
// 不过 Nacos 提供带权随机选择一个健康节点，其实不需要维护；这里先留着，防止后续需要
// @param serviceName 需要获取节点的服务名称
// @return 错误信息
func (n *NacosClient) instancesWatch(serviceNames []string) error {
	// 先拉取所有服务节点信息，然后建立订阅
	serviceInstances := make(map[string][]ServiceInstance)
	for _, serviceName := range serviceNames {
		instances, err := n.Cli.SelectInstances(vo.SelectInstancesParam{
			ServiceName: serviceName,
			HealthyOnly: true,
		})

		// 获取发生错误
		if err != nil {
			return err
		}
		// 该服务无可用节点
		if len(instances) == 0 {
			continue
		}

		for _, instance := range instances {
			instance := ServiceInstance{
				Port:   instance.Port,
				Ip:     instance.Ip,
				Weight: instance.Weight,
			}
			serviceInstances[serviceName] = append(serviceInstances[serviceName], instance)
		}
	}

	n.lock.Lock()
	n.instances = serviceInstances
	n.lock.Unlock()

	// 给每个服务建立订阅
	for _, serviceName := range serviceNames {
		name := serviceName // 订阅是异步调用，防止闭包捕获导致name被覆盖

		err := n.Cli.Subscribe(&vo.SubscribeParam{
			ServiceName: name,
			SubscribeCallback: func(services []model.SubscribeService, err error) {

				// 回调更新节点列表
				n.lock.Lock()
				defer n.lock.Unlock()

				log.Printf("节点更新: %v,可用节点:", name)
				n.instances[name] = nil // 替换旧内容
				for _, service := range services {
					instance := ServiceInstance{
						Port:   service.Port,
						Ip:     service.Ip,
						Weight: service.Weight,
					}
					log.Printf("节点: %v, %v", service.Ip, service.Port)
					n.instances[name] = append(n.instances[name], instance)
				}
			},
		})
		if err != nil {
			return err
		}

	}
	return nil
}
