package main

import (
	"bufio"
	"context"
	"errors"
	"go-infra/pkg/logger"
	"go-infra/pkg/nacos"
	"go-infra/services/file-service/internel/config"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// 1. Listen Addr
// 2. gin 服务器在单独 goroutine 中
// 3. 主 goroutine 完成 nacos 的服务注册
// 4. Press Enter，开始服务清理流程
// 5. 像 gin 服务器发送 Shutdown，gin 服务停止
// 6. nacos 取消注册

func main() {
	logger.HandleLogger()

	cfg, err := config.Load("")
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	gin.SetMode(cfg.Server.GinMode)
	router := newRouter(cfg.OSS.Endpoint, cfg.OSS.Bucket)
	server := &http.Server{Handler: router}
	addr := cfg.Server.ListenAddr()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("Failed to listen on port", "error", err)
		os.Exit(1)
	}
	slog.Info("Server running on port", "port", cfg.Server.Port)

	// 因为要注册到 nacos，所以要单开一个 goroutine
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Failed to serve", "error", err)
			os.Exit(1)
		}
	}()

	// 将实例注册到 nacos
	nacosClient := nacos.NacosClient{}
	err = nacosClient.Init(
		cfg.Nacos.Namespace,
		cfg.Nacos.TimeoutMs,
		cfg.Nacos.User,
		cfg.Nacos.Password,
		"warn",
		cfg.Nacos.Ip,
		cfg.Nacos.Port,
	)
	if err != nil {
		slog.Error("Failed to initialize nacos client", "error", err)
		os.Exit(1)
	}
	ok, err := nacosClient.RegisterInstance(
		cfg.Server.Ip,
		cfg.Server.Port,
		cfg.Nacos.ServiceName,
		cfg.Nacos.Weight,
		cfg.Nacos.Ephemeral,
	)
	if err != nil || !ok {
		slog.Error("Failed to register instance to nacos", "error", err)
		os.Exit(1)
	}
	slog.Info("Instance registered to nacos successfully", "serviceName", cfg.Nacos.ServiceName, "ip", cfg.Server.Ip, "port", cfg.Server.Port)

	// 主动从 nacos 注销实例
	defer func() {
		ok, err := nacosClient.DeregisterInstance(
			cfg.Server.Ip,
			cfg.Server.Port,
			cfg.Nacos.ServiceName,
			cfg.Nacos.Ephemeral,
		)
		if err != nil || !ok {
			slog.Error("Failed to deregister instance from nacos", "error", err)
			return
		}
		slog.Info("Instance deregistered from nacos", "serviceName", cfg.Nacos.ServiceName, "ip", cfg.Server.Ip, "port", cfg.Server.Port)
	}()

	quit := make(chan struct{}, 1)
	slog.Info("Press Enter to exit...")
	input := bufio.NewScanner(os.Stdin)
	if input.Scan() {
		quit <- struct{}{}
	}
	<-quit

	// gin 服务优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("gin unable to close gracefully", "error", err)
		return
	}
	slog.Info("gin closed gracefully")
}
