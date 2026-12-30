package router

import (
	"go-infra/pkg/constants"
	"go-infra/services/user-service/internel/common"
	"go-infra/services/user-service/internel/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BindAppRouter(app_router *gin.RouterGroup, app_handler *handler.UserHandlerApp) {
	app_router.GET("/user_info", app_handler.GetUserInfo)
	app_router.POST("/send_verification_code", app_handler.SendVerificationCode)
	app_router.POST("/login_by_nickname", app_handler.LoginByNicknameApp)
	app_router.POST("/login_by_email", app_handler.LoginByEmailApp)
	app_router.POST("/create_user", app_handler.CreateUserApp)
	app_router.POST("/set_user_description", app_handler.SetUserDescriptionApp)
	app_router.POST("/set_user_school", app_handler.SetUserSchoolApp)
	app_router.POST("/set_user_major", app_handler.SetUserMajorApp)

	app_router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, common.Response{
			Code:   constants.SUCCESS,
			ErrMsg: constants.GetErrMsg(constants.SUCCESS),
			Data:   "OK",
		})
	})
}
