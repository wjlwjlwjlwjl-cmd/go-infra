package handler

// 网关进行统一认证，并将 user_id 放到 header 里，其他服务不需要再解析 token
// 除了服务器内部错误，其他业务错误，如用户不存在，请求本身成功，信息通过业务状态码传递

import (
	"context"
	"fmt"
	"net/http"
	"unicode/utf8"

	"go-infra/pkg/constants"
	"go-infra/services/user-service/internel/common"
	"go-infra/services/user-service/internel/service"

	"github.com/gin-gonic/gin"
)

type UserHandlerApp struct {
	service *service.UserService
}

func (handler *UserHandlerApp) Init(service *service.UserService) {
	handler.service = service
}

func (handler *UserHandlerApp) GetUserInfo(c *gin.Context) {
	user_id := c.GetHeader(constants.USER_ID_HEADER)

	if user_id == "" {
		c.JSON(http.StatusUnauthorized, common.Response{
			Code:   constants.UNAUTHORIZED,
			ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
		})
		return
	}
	userInfo, code := handler.service.GetUserInfo(context.Background(), user_id)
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
			Data:   userInfo,
		})
		return
	}
}

func (handler *UserHandlerApp) LoginByNicknameApp(c *gin.Context) {
	nickname := c.PostForm("nickname")
	password := c.PostForm("password")

	if nickname == "" || password == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	token, code := handler.service.LoginByNickname(context.Background(), nickname, password, 0)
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

func (handler *UserHandlerApp) LoginByEmailApp(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	if email == "" || password == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	token, code := handler.service.LoginByEmail(context.Background(), email, password, 0)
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

// 发送邮箱验证码
func (handler *UserHandlerApp) SendVerificationCode(c *gin.Context) {
	email := c.PostForm("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}
	code := handler.service.SendVerificationCode(context.Background(), email)
	if code == constants.INTERNAL_SERVER_ERROR {
		fmt.Println(code, constants.GetErrMsg(code))
		c.JSON(http.StatusInternalServerError, common.Response{
			Code:   code,
			ErrMsg: constants.GetErrMsg(code),
		})
		return
	} else {
		c.JSON(http.StatusOK, common.Response{
			Code:   code,
			ErrMsg: constants.GetErrMsg(code),
		})
		return
	}
}

func (handler *UserHandlerApp) CreateUserApp(c *gin.Context) {
	nickname := c.PostForm("nickname")
	password := c.PostForm("password")
	email := c.PostForm("email")
	verification_code := c.PostForm("code")

	if nickname == "" || password == "" || email == "" || verification_code == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	code := handler.service.CreateUser(context.Background(), nickname, password, email, verification_code, 0)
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

func (handler *UserHandlerApp) SetUserDescriptionApp(c *gin.Context) {
	user_id := c.GetHeader(constants.USER_ID_HEADER)
	if user_id == "" {
		c.JSON(http.StatusUnauthorized, common.Response{
			Code:   constants.UNAUTHORIZED,
			ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
		})
	}

	description := c.PostForm("description")
	if utf8.RuneCountInString(description) > 255 || description == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	code := handler.service.SetUserDescription(context.Background(), user_id, description)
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
		return
	}
}

func (handler *UserHandlerApp) SetUserSchoolApp(c *gin.Context) {
	user_id := c.GetHeader(constants.USER_ID_HEADER)
	if user_id == "" {
		c.JSON(http.StatusUnauthorized, common.Response{
			Code:   constants.UNAUTHORIZED,
			ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
		})
	}

	school := c.PostForm("school")
	if utf8.RuneCountInString(school) > 100 || school == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	code := handler.service.SetUserSchool(context.Background(), user_id, school)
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

func (handler *UserHandlerApp) SetUserMajorApp(c *gin.Context) {
	user_id := c.GetHeader(constants.USER_ID_HEADER)
	if user_id == "" {
		c.JSON(http.StatusUnauthorized, common.Response{
			Code:   constants.UNAUTHORIZED,
			ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
		})
	}

	major := c.PostForm("major")
	if utf8.RuneCountInString(major) > 100 || major == "" {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_PARAM,
			ErrMsg: constants.GetErrMsg(constants.INVALID_PARAM),
		})
		return
	}

	code := handler.service.SetUserMajor(context.Background(), user_id, major)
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

// 普通用户有头像设置、展示服务
func (handler *UserHandlerApp) GetAvatarUploadUrl(c *gin.Context) {
	// 去调用文件子服务获取预签名上传连接，前端自行上传。
	// 前端只需要请求即可，后端会自动生成完整的 put url
	suffix := c.Query("suffix") // 文件后缀，名称有后端生成
	if handler.validateSuffix(suffix) {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:   constants.INVALID_AVATAR_SUFFIX,
			ErrMsg: constants.GetErrMsg(constants.INVALID_AVATAR_SUFFIX),
		})
		return
	}

}

func (handler *UserHandlerApp) ConfirmAvatarUpload(c *gin.Context) {

}

func (handler *UserHandlerApp) validateSuffix(suffix string) bool {
	if suffix == "" {
		return false
	}
	if suffix != "jpg" && suffix != "jpeg" && suffix != "png" && suffix != "webp" {
		return false
	}
	return true

}
