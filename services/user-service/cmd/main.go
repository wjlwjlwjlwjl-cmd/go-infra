package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"go-infra/pkg/mail"
	"go-infra/pkg/postgres"
	"go-infra/pkg/redis"
	"go-infra/services/user-service/internel/config"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal(err)
	}

	gin.SetMode(cfg.Server.GinMode)

	pg_cli := postgres.PostgresClient{}
	if err := pg_cli.Init(
		cfg.Postgres.Host,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.DBName,
		cfg.Postgres.Port,
		cfg.Postgres.DryRun,
	); err != nil {
		log.Fatal(err)
	}
	redis_cli := redis.RedisClient{}
	mail_cli := mail.NewMailSender(cfg.Mail.Host, cfg.Mail.Port, os.Getenv("SMTP_ACCOUNT"), os.Getenv("SMTP_PASSWORD"))
	fmt.Println(cfg.Mail.Host, cfg.Mail.Port, os.Getenv("SMTP_ACCOUNT"), os.Getenv("SMTP_PASSWORD"))
	if err := redis_cli.InitClient(context.Background(), cfg.Redis.Addr); err != nil {
		log.Fatal(err)
	}

	router := newRouter(&pg_cli, &redis_cli, mail_cli)
	addr := cfg.Server.ListenAddr()
	log.Printf("Server running on port %d", cfg.Server.Port)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}