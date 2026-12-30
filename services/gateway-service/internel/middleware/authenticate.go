package middleware

import (
	"context"
	"fmt"
	"go-infra/pkg/constants"
	"go-infra/pkg/jwt"
	"go-infra/pkg/redis"
	"go-infra/services/gateway-service/internel/common"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthenticateMiddleware struct {
	whitelist []string           // 鉴权白名单
	redis_cli *redis.RedisClient // 去 redis 获取用户态
}

// 初始化 redis client 和鉴权白名单
func (am *AuthenticateMiddleware) Init(whitelist []string, redis_cli *redis.RedisClient) {
	am.whitelist = whitelist
	am.redis_cli = redis_cli
}

// 需要管理员身份的都以 /admin/xxxx 的形式构成。需要管理员身份的校验用户身份，普通接口只查看是否存在用户态
func isAdminPath(path string) bool {
	return strings.HasPrefix(path, "/admin/")
}

// 用户鉴权中间件
func (am *AuthenticateMiddleware) Authenticate(c *gin.Context) {
	path := c.Request.URL.Path // 例如 /app/user_info
	slog.Info("authenticate middleware", "path", path)
	if slices.Contains(am.whitelist, path) {
		// 白名单直接放行
	} else {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, common.Response{
				Code:   constants.UNAUTHORIZED,
				ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
			})
			c.Abort() // 缺少 token 直接 401
			return
		}

		user_id, err := jwt.GetUserIdFromJWT(token)
		if err != nil || user_id == "" {
			c.JSON(http.StatusUnauthorized, common.Response{
				Code:   constants.UNAUTHORIZED,
				ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
			})
			c.Abort() // 非法 token 直接 401
			return
		}
		role, err := jwt.GetRoleFromJWT(token)
		if err != nil || role == constants.UNKNOWN {
			c.JSON(http.StatusUnauthorized, common.Response{
				Code:   constants.UNAUTHORIZED,
				ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
			})
			c.Abort() // 非法 token 直接 401
			return
		}

		if isAdminPath(path) {
			// 是管理员路径，强制按照 admin 的方式验证
			key := fmt.Sprintf(constants.ADMIN_TOKEN_KEY, user_id)
			cnt, err := am.redis_cli.Exists(context.Background(), key)
			if err != nil {
				slog.Error("redis error", "error", err)
				c.JSON(http.StatusInternalServerError, common.Response{
					Code:   constants.INTERNAL_SERVER_ERROR,
					ErrMsg: constants.GetErrMsg(constants.INTERNAL_SERVER_ERROR),
				})
				c.Abort() // 内部错误直接 500
				return
			}

			if cnt <= 0 {
				c.JSON(http.StatusUnauthorized, common.Response{
					Code:   constants.UNAUTHORIZED,
					ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
				})
				c.Abort() // 非法 token 直接 401
				return
			}
		} else {
			var key string
			// 不是管理员路径，按照自己声明的身份验证
			switch role {
			case constants.ADMIN:
				key = fmt.Sprintf(constants.ADMIN_TOKEN_KEY, user_id)
			case constants.USER:
				key = fmt.Sprintf(constants.USER_TOKEN_KEY, user_id)
			}

			cnt, err := am.redis_cli.Exists(context.Background(), key)
			if err != nil {
				slog.Error("redis error", "error", err)
				c.JSON(http.StatusInternalServerError, common.Response{
					Code:   constants.INTERNAL_SERVER_ERROR,
					ErrMsg: constants.GetErrMsg(constants.INTERNAL_SERVER_ERROR),
				})
				c.Abort() // 内部错误直接 500
				return
			}
			if cnt <= 0 {
				c.JSON(http.StatusUnauthorized, common.Response{
					Code:   constants.UNAUTHORIZED,
					ErrMsg: constants.GetErrMsg(constants.UNAUTHORIZED),
				})
				c.Abort() // 非法 token 直接 401
				return
			}
		}

		// 用户合法，将身份信息放到 header 中
		c.Header("X-User-Id", user_id)
		c.Header("X-User-Role", strconv.Itoa(int(role)))
	}
}
