package router

import (
	"go-infra/pkg/constants"
	"go-infra/services/file-service/internel/common"
	"go-infra/services/file-service/internel/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BindAppRouter(router *gin.Engine, app_handler *handler.FileHandler) {
	router.GET("/upload", app_handler.PresignedUpload)
	router.GET("/download", app_handler.PresignedDownload)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, common.Response{
			Code:   constants.SUCCESS,
			ErrMsg: constants.GetErrMsg(constants.SUCCESS),
			Data:   "OK",
		})
	})
}
