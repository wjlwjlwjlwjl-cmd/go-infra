package handler

import (
	"context"
	"go-infra/pkg/constants"
	"go-infra/services/user-service/internel/common"
	"go-infra/services/user-service/internel/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandlerAdmin struct {
	service *service.UserService
}

func (handler *UserHandlerAdmin) Init(service *service.UserService) {
	handler.service = service
}

func (handler *UserHandlerAdmin) GetUserOutline(c *gin.Context) {
	user_outline, code := handler.service.GetUserOutline(context.Background())
	if code == constants.INTERNAL_SERVER_ERROR {
		c.JSON(http.StatusInternalServerError, common.Response{
			Code:   code,
			ErrMsg: constants.GetErrMsg(code),
		})
	} else {
		c.JSON(http.StatusOK, common.Response{
			Code:   code,
			ErrMsg: constants.GetErrMsg(code),
			Data:   user_outline,
		})
	}
}

func (handler *UserHandlerAdmin) GetUserList(c *gin.Context) {
	page, err1 := strconv.Atoi(c.Query("page"))
	page_size, err2 := strconv.Atoi(c.Query("page_size"))
	if err1 != nil || err2 != nil || page < 0 || page_size < 0{
		c.JSON(http.StatusBadRequest, common.Response{
			Code: constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
	}

	user_list, code := handler.service.GetUserList(context.Background(), page, page_size)
	if code == constants.INTERNAL_SERVER_ERROR {
		c.JSON(http.StatusInternalServerError, common.Response{
			Code: code,
			ErrMsg: constants.GetErrMsg(code),
		})
	} else{
		c.JSON(http.StatusOK, common.Response{
			Code: code,
			ErrMsg: constants.GetErrMsg(code),
			Data: user_list,
		})
	}
}

func (handler *UserHandlerAdmin) LoginByNicknameAdmin(c *gin.Context) {
	nickname := c.PostForm("nickname")
	password := c.PostForm("password")

	if nickname == "" || password == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	token, code := handler.service.LoginByNickname(context.Background(), nickname, password, 1)
	if code == constants.INTERNAL_SERVER_ERROR {
		c.JSON(http.StatusInternalServerError,
			common.Response{
				Code:   code,
				ErrMsg: constants.GetErrMsg(code),
			},
		)
		return
	} else {
		c.JSON(http.StatusOK, common.Response{
			Code:   code,
			ErrMsg: constants.GetErrMsg(code),
			Data:   token,
		})
		return
	}
}

func (handler *UserHandlerAdmin) LoginByEmailAdmin(c* gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	if email == "" || password == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	token, code := handler.service.LoginByEmail(context.Background(), email, password, 1)
	if code == constants.INTERNAL_SERVER_ERROR {
		c.JSON(http.StatusInternalServerError,
			common.Response{
				Code:   code,
				ErrMsg: constants.GetErrMsg(code),
			},
		)
		return
	} else {
		c.JSON(http.StatusOK, common.Response{
			Code:   code,
			ErrMsg: constants.GetErrMsg(code),
			Data:   token,
		})
		return
	}
}

func (handler *UserHandlerAdmin) CreateUserAdmin(c *gin.Context){
	nickname := c.PostForm("nickname")
	password := c.PostForm("password")
	email := c.PostForm("email")

	if nickname == "" || password == "" || email == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	code := handler.service.CreateUser(context.Background(), nickname, password, email, "", 1)
	if code == constants.INTERNAL_SERVER_ERROR {
		c.JSON(http.StatusInternalServerError,
			common.Response{
				Code:   code,
				ErrMsg: constants.GetErrMsg(code),
			},
		)
	} else {
		c.JSON(http.StatusOK, common.Response{
			Code:   code,
			ErrMsg: constants.GetErrMsg(code),
		})
	}
}

func (handler *UserHandlerAdmin) SetUserStatus(c *gin.Context){
	user_id := c.PostForm("user_id")
	status_str := c.PostForm("status")

	if user_id == "" || status_str == ""{
		c.JSON(http.StatusBadRequest, common.Response{
			Code: constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}
	status, err := strconv.Atoi(status_str)
	if err != nil {
		c.JSON(http.StatusBadRequest, common.Response{
			Code: constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}
	code := handler.service.SetUserStatus(context.Background(), user_id, status)
	if code == constants.INTERNAL_SERVER_ERROR {
		c.JSON(http.StatusInternalServerError, common.Response{
			Code: code,
			ErrMsg: constants.GetErrMsg(code),
		})
		return
	} else {
		c.JSON(http.StatusOK, common.Response{
			Code: code,
			ErrMsg: constants.GetErrMsg(code),
		})
		return
	}
}