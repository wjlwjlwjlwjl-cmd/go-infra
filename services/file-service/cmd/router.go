package main

import (
	"go-infra/services/file-service/internal/handler"
	file_router "go-infra/services/file-service/internal/router"
	"go-infra/services/file-service/internal/service"

	"github.com/gin-gonic/gin"
)

func newRouter(region_id string, bucket_name string) *gin.Engine {
	router := gin.Default()

	file_service := service.FileService{}
	file_service.Init(region_id, bucket_name)

	file_handler := handler.FileHandler{}
	file_handler.Init(&file_service)

	file_router.BindAppRouter(router, &file_handler)

	return router
}
