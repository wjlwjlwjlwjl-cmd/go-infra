package main

import (
	"fmt"
	"go-infra/pkg/nacos"
	"log"
	"sync"
	"time"
)

var wg sync.WaitGroup

func mockServer(ip string, port uint64, serviceName string, weight float64, ephemeral bool) {
	nacosClient := nacos.NacosClient{}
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

	time.Sleep(20 * time.Second)

	defer func() {
		success, err := nacosClient.DeregisterInstance(ip, port, serviceName, ephemeral)
		if err != nil {
			log.Fatalf("注销实例失败: %v", err)
		}
		if !success {
			log.Fatalf("注销实例失败")
		}
		log.Printf("注销实例成功")
		wg.Done()
	}()
}

func main() {
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go mockServer("172.18.0.1", 9000+uint64(i), "test_service1", 1.0, true)
	}

	fmt.Println("mock working...")
	wg.Wait()
	fmt.Println("mock finished")
}
