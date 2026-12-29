package main

import (
	"log"
	"go-infra/services/file-service/internel/config"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal(err)
	}

	gin.SetMode(cfg.Server.GinMode)

	router := newRouter(cfg.OSS.Endpoint, cfg.OSS.Bucket)
	addr := cfg.Server.ListenAddr()
	log.Printf("Server running on port %d", cfg.Server.Port)
	if err := router.Run(addr); err != nil {
	}
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}