package user

import (
	"context"
	"fmt"
	"go-infra/pkg/bcrypt"
	"go-infra/pkg/constants"
	"go-infra/pkg/redis"
	"time"
)

// 数据库层会返回相应的错误码，这里向上抛即可，handler 自己处理即可

type UserService struct {
	repository *UserRepository
	redis_cli  *redis.RedisClient // 用来完成缓存键设置
}

// 初始化服务端
func (service *UserService) Init(repository *UserRepository) {
	service.repository = repository
}

// 获取用户信息
func (service *UserService) GetUserInfo(user_id string) (UserInfo, int) {
	return service.repository.GetUserInfo(user_id)
}

// 通过昵称登陆
func (service *UserService) LoginByNickname(nickname string, password string) (bool, int) {
	rst, code, user_id := service.repository.LoginByNickname(nickname, password)

	// 如果登陆成功，则签发 jwt token，并设置 redis 缓存
	if code == constants.SUCCESS {
		//token := jwt.NewToken(user_id, )

		key := fmt.Sprintf(constants.TOKEN_KEY, user_id)
		exp := time.Duration(constants.TOKEN_KEY_EXPIRE) * time.Minute
		_ = service.redis_cli.Set(context.Background(), key, "", exp)
	}

	return rst, code
}

// 通过邮箱登陆
func (service *UserService) LoginByEmail(email string, password string) (bool, int) {
	//return service.repository.LoginByEmail(email, password)
	rst, code, user_id := service.repository.LoginByEmail(email, password)

	// 如果登陆成功，则签发 jwt token，并设置 redis 缓存
	if code == constants.SUCCESS {
		//token := jwt.NewToken(user_id, )

		key := fmt.Sprintf(constants.TOKEN_KEY, user_id)
		exp := time.Duration(constants.TOKEN_KEY_EXPIRE) * time.Minute
		_ = service.redis_cli.Set(context.Background(), key, "", exp)
	}

	return rst, code
}

// 创建用户
func (service *UserService) CreateUser(
	ctx context.Context,
	nickname string,
	password string,
	email string,
	user_id uint,
) int {
	saltedPassword, err := bcrypt.GenerateSaltedPassword(password)
	if err != nil {
		return constants.BCRYPT_ERROR
	}
	return service.repository.CreateUser(ctx, nickname, saltedPassword, email, user_id)
}

// 设置用户昵称
func (service *UserService) SetUserDescription(
	ctx context.Context,
	user_id string,
	description string,
) int {
	return service.repository.SetUserDescription(ctx, user_id, description)
}

// 设置用户学校
func (service *UserService) SetUserSchool(
	ctx context.Context,
	user_id string,
	school string,
) int {
	return service.repository.SetUserSchool(ctx, user_id, school)
}

// 设置用户专业
func (service *UserService) SetUserMajor(
	ctx context.Context,
	user_id string,
	major string,
) int {
	return service.repository.SetUserMajor(ctx, user_id, major)
}

// 设置用户黑名单
func (service *UserService) SetUserStatus(
	ctx context.Context,
	user_id string,
	status int,
) int {
	return service.repository.SetUserStatus(ctx, user_id, status)
}
