package router

import (
	"go-infra/pkg/constants"
	"go-infra/pkg/redis"
	"go-infra/services/gateway-service/internel/common"
	"go-infra/services/gateway-service/internel/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitGatewayRouter(router *gin.Engine, whitelist []string, redis_cli *redis.RedisClient) {
	authenticate_middleware := middleware.AuthenticateMiddleware{}
	authenticate_middleware.Init(whitelist, redis_cli)

	router.Use(authenticate_middleware.Authenticate)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, common.Response{
			Code:   constants.SUCCESS,
			ErrMsg: constants.GetErrMsg(constants.SUCCESS),
			Data:   "OK",
		})
	})
}
