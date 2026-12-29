package router

import (
	"go-infra/services/file-service/internel/handler"

	"github.com/gin-gonic/gin"
)

func BindAppRouter(app_router *gin.RouterGroup, app_handler *handler.FileHandler) {
	app_router.GET("/upload", app_handler.PresignedUpload)
	app_router.GET("/download", app_handler.PresignedDownload)
}
