package main

import (
	"fmt"
	"go-infra/pkg/nacos"
	"log"
	"time"
)

func main() {
	nacosClient := &nacos.NacosClient{}
	err := nacosClient.Init("test_namespace", 10000, false, "nacos", "nacos", "warn", "172.18.0.1", 8848)
	if err != nil {
		log.Fatalf("初始化服务发现客户端失败: %v", err)
	}

	success, err := nacosClient.RegisterInstance("172.18.0.1", 9001, "service1", 1.0, true)
	if err != nil {
		log.Fatalf("注册实例失败: %v", err)
	}
	if !success {
		log.Fatalf("注册实例失败")
	}
	log.Printf("注册实例成功")

	fmt.Println("mock working...")
	for {
		time.Sleep(1 * time.Second)
	}
}
