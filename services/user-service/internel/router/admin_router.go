package router

import (
	"go-infra/pkg/constants"
	"go-infra/services/user-service/internel/common"
	"go-infra/services/user-service/internel/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BindAdminRouter(admin_router *gin.RouterGroup, admin_handler *handler.UserHandlerAdmin) {
	admin_router.GET("/get_user_outline", admin_handler.GetUserOutline)
	admin_router.GET("/get_user_list", admin_handler.GetUserList)
	admin_router.POST("/login_by_nickname", admin_handler.LoginByNicknameAdmin)
	admin_router.POST("/login_by_email", admin_handler.LoginByEmailAdmin)
	admin_router.POST("/create_user_admin", admin_handler.CreateUserAdmin)
	admin_router.POST("/set_user_status", admin_handler.SetUserStatus)

	admin_router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, common.Response{
			Code:   constants.SUCCESS,
			ErrMsg: constants.GetErrMsg(constants.SUCCESS),
			Data:   "OK",
		})
	})
}
