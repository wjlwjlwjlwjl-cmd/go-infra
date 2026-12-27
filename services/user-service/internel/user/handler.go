package user

import (
	"go-infra/pkg/constants"
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *UserService
}

func (handler *UserHandler) Init(service *UserService) {
	handler.service = service
}

func (handler *UserHandler) GetUserInfo(c *gin.Context) {
	user_id := c.GetHeader(constants.USER_ID_HEADER)

	if user_id == "" {
		c.JSON(http.StatusUnauthorized, Response {
			Code: constants.UNAUTHORIZED,
			Data: constants.GetErrMsg(constants.UNAUTHORIZED),
		})
	}
	userInfo, code := handler.service.GetUserInfo(user_id)
	if code != constants.SUCCESS {
		c.JSON(http.StatusInternalServerError, 
			Response {
				Code: code,
				Data: constants.GetErrMsg(code),
			},
		)
		return
	}
	c.JSON(http.StatusOK, Response {
		Code: code,
		Data: userInfo,
	})
}

func (handler *UserHandler) LoginByNickname(c *gin.Context){
	nickname := c.PostForm("nickname")
	password := c.PostForm("password")
	if nickname == "" || password == "" || utf8.RuneCountInString(nickname) > 100 || utf8.RuneCountInString(password) > 100{
		c.JSON(http.StatusBadRequest, Response {
			Code: constants.INVALID_PARAM,
			Data: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}
	
}