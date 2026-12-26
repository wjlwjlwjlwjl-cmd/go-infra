package nacos

import "testing"

func TestNacosClient_Init(t *testing.T) {
	nacosClient := &NacosClient{}
	err := nacosClient.Init("test", 10000, false, "nacos", "nacos", "warn", "172.18.0.1", 8848)
	if err != nil {
		t.Fatalf("初始化服务发现客户端失败: %v", err)
	}
	t.Log("初始化服务发现客户端成功")
}
