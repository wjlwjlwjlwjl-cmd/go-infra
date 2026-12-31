package main

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"go-infra/pkg/logger"
	"go-infra/pkg/mail"
	"go-infra/pkg/nacos"
	"go-infra/pkg/postgres"
	"go-infra/pkg/redis"
	"go-infra/services/user-service/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {
	logger.HandleLogger()

	cfg, err := config.Load("")
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	pg_cli := postgres.PostgresClient{}
	if err := pg_cli.Init(cfg.Postgres.Host, cfg.Postgres.User, cfg.Postgres.Password,
		cfg.Postgres.DBName, cfg.Postgres.Port, cfg.Postgres.DryRun); err != nil {
		slog.Error("Failed to initialize postgres client", "error", err)
		os.Exit(1)
	}
	redis_cli := redis.RedisClient{}
	if err := redis_cli.InitClient(context.Background(), cfg.Redis.Addr); err != nil {
		slog.Error("Failed to initialize redis client", "error", err)
		os.Exit(1)
	}
	mail_cli := mail.NewMailSender(cfg.Mail.Host, cfg.Mail.Port, os.Getenv("SMTP_ACCOUNT"), os.Getenv("SMTP_PASSWORD"))

	gin.SetMode(cfg.Server.GinMode)
	router := newRouter(&pg_cli, &redis_cli, mail_cli)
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
