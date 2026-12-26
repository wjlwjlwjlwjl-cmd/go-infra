package nacos

import (
	"testing"
	"time"
)

func TestNacosClient_Init(t *testing.T) {
	nacosClient := &NacosClient{}
	err := nacosClient.Init("test_namespace", 10000, "nacos", "nacos", "warn", "172.18.0.1", 8848)
	if err != nil {
		t.Fatalf("初始化服务发现客户端失败: %v", err)
	}
	t.Log("初始化服务发现客户端成功")

	// 注册节点、主动下线节点的测试放在 services 中，模拟微服务节点

	// 获取服务实例列表的测试
	/*err = nacosClient.InstancesWatch([]string{"test_service1", "test_service2"})
	if err != nil {
		t.Fatalf("获取服务实例列表失败: %v", err)
	}
	t.Log("获取服务实例列表成功")*/

	instances, err := nacosClient.GetInstances("test_service1")
	if err != nil {
		t.Fatalf("获取服务实例列表失败: %v", err)
	}
	t.Logf("ip: %s, port: %d, weight: %f",
		instances.Ip, instances.Port, instances.Weight)

	time.Sleep(20 * time.Second)

	t.Logf("20秒后，获取服务实例列表(全部节点下线)")
	instances, err = nacosClient.GetInstances("test_service1")
	if err != nil {
		t.Logf("获取服务实例列表失败(预期): %v", err)
	} else {
		t.Fatalf("获取服务实例列表失败(预期之外): %v", err)
	}
}
