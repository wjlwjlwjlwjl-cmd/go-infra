package main

import (
	"go-infra/services/file-service/internel/handler"
	file_router "go-infra/services/file-service/internel/router"
	"go-infra/services/file-service/internel/service"

	"github.com/gin-gonic/gin"
)

func newRouter(region_id string, bucket_name string) *gin.Engine {
	router := gin.Default()

	file_service := service.FileService{}
	file_service.Init(region_id, bucket_name)

	file_handler := handler.FileHandler{}
	file_handler.Init(&file_service)

	file_r := router.Group("/file")
	file_router.BindAppRouter(file_r, &file_handler)

	return router
}