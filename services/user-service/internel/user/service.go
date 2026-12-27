package user

import (
	"context"
	"go-infra/pkg/bcrypt"
	"go-infra/pkg/constants"
)

// 数据库层会返回相应的错误码，这里向上抛即可，handler 自己处理即可

type UserService struct {
	repository *UserRepository
}

func (service *UserService) Init(repository *UserRepository) {
	service.repository = repository
}

func (service *UserService) GetUserInfo(user_id string) (UserInfo, int) {
	return service.repository.GetUserInfo(user_id)
}

func (service *UserService) LoginByNickname(nickname string, password string) (bool, int) {
	return service.repository.LoginByNickname(nickname, password)
}

func (service *UserService) LoginByEmail(email string, password string)(bool, int) {
	return service.repository.LoginByEmail(email, password)
}

func (service *UserService) CreateUser (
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

func (service *UserService) SetUserDescription(
	ctx context.Context,
	user_id string,
	description string,
) int {
	return service.repository.SetUserDescription(ctx, user_id, description)
}

func (service *UserService) SetUserSchool(
	ctx context.Context,
	user_id string,
	school string,
) int {
	return service.repository.SetUserSchool(ctx, user_id, school)
}

func (service *UserService) SetUserMajor(
	ctx context.Context,
	user_id string,
	major string,
) int {	
	return service.repository.SetUserMajor(ctx, user_id, major)
}

func (service *UserService) SetUserStatus(
	ctx context.Context,
	user_id string,
	status int,
) int {
	return service.repository.SetUserStatus(ctx, user_id, status)
}