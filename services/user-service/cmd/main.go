package main

import (
	"context"
	"log"

	"go-infra/pkg/postgres"
	"go-infra/pkg/redis"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)

	pg_cli := postgres.PostgresClient{}
	if err := pg_cli.Init("127.0.0.1", "diinkikot", "123", "test_db", 5432, false); err != nil {
		log.Fatal(err)
	}
	redis_cli := redis.RedisClient{}
	if err := redis_cli.InitClient(context.Background(), "127.0.0.1:6379"); err != nil {
		log.Fatal(err)
	}

	router := newRouter(&pg_cli, &redis_cli)
	log.Println("Server running on port 8000")
	if err := router.Run(":8000"); err != nil {
		log.Fatal(err)
	}
}