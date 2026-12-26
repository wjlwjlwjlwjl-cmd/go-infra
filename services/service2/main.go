package main

import (
	"bufio"
	"fmt"
	"go-infra/pkg/nacos"
	"log"
	"os"
)

const (
	ip          = "172.18.0.1"
	port        = 9001
	serviceName = "test_service2"
	weight      = 1.0
	ephemeral   = true
)

func main() {
	nacosClient := &nacos.NacosClient{}
	err := nacosClient.Init("test_namespace", 10000, "nacos", "nacos", "warn", "172.18.0.1", 8848)
	if err != nil {
		log.Fatalf("初始化服务发现客户端失败: %v", err)
	}

	success, err := nacosClient.RegisterInstance(ip, port, serviceName, weight, ephemeral)
	if err != nil {
		log.Fatalf("注册实例失败: %v", err)
	}
	if !success {
		log.Fatalf("注册实例失败")
	}
	log.Printf("注册实例成功")

	defer func() {
		success, err := nacosClient.DeregisterInstance(ip, port, serviceName, ephemeral)
		if err != nil {
			log.Fatalf("注销实例失败: %v", err)
		}
		if !success {
			log.Fatalf("注销实例失败")
		}
		log.Printf("注销实例成功")
	}()

	fmt.Println("mock working...(press enter to exit)")
	input := bufio.NewScanner(os.Stdin)
	if input.Scan() {
	}
}
