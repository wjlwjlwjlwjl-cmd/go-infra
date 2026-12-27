package user

import (
	"context"
	"errors"
	"strconv"

	"go-infra/pkg/bcrypt"
	"go-infra/pkg/constants"
	"go-infra/services/user-service/internel/user/common"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

// 初始化
// @param db *gorm.DB 数据库连接
func (repo *UserRepository) Init(db *gorm.DB) {
	repo.db = db
}

// 获取用户信息
// @param user_id string 用户ID
// @return UserInfo 用户信息
// @return int 状态码
func (repo *UserRepository) GetUserInfo(user_id string) (user.UserInfo, int) {
	user := User{}
	err := repo.db.Where("user_id = ?", user_id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return UserInfo{}, constants.USER_NOT_FOUND
	}
	if err != nil {
		return UserInfo{}, constants.DATABASE_ERROR
	}

	user_info := UserInfo{
		UserId:      user.UserId,
		Role:        user.Role,
		Nickname:    user.Nickname,
		Email:       user.Email,
		Description: user.Description,
		School:      user.School,
		Major:       user.Major,
	}
	return user_info, constants.SUCCESS
}

// 通过昵称登录（会对黑名单用户校验）
// @param nickName string 昵称
// @param password string （带盐）密码
// @return bool 是否成功
// @return int 状态码
// @return string 用户ID
func (repo *UserRepository) LoginByNickname(nickName string, password string) (bool, int, string) {
	context := context.Background()
	user, err := gorm.G[User](repo.db).Where("nickname = ?", nickName).First(context)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, constants.USER_NOT_FOUND, ""
	}
	if err != nil {
		return false, constants.DATABASE_ERROR, ""
	}

	if user.Status == 0 {
		return false, constants.USER_BLACK, ""
	}

	ok, err := bcrypt.CompareSaltedPassword(password, user.Password)
	if err != nil {
		return false, constants.BCRYPT_ERROR, ""
	}
	if !ok {
		return false, constants.PASSWORD_INCORRECT, ""
	}

	return true, constants.SUCCESS, strconv.FormatUint(uint64(user.UserId), 10)
}

// 通过邮箱登录（会对黑名单用户校验）
// @param email string 邮箱
// @param password string （带盐）密码
// @return bool 是否成功
// @return int 状态码
// @return string 用户ID
func (repo *UserRepository) LoginByEmail(email string, password string) (bool, int, string) {
	context := context.Background()
	user, err := gorm.G[User](repo.db).Where("email = ?", email).First(context)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, constants.USER_NOT_FOUND, ""
	}
	if err != nil {
		return false, constants.DATABASE_ERROR, ""
	}

	if user.Status == 0 {
		return false, constants.USER_BLACK, ""
	}

	ok, err := bcrypt.CompareSaltedPassword(password, user.Password)
	if err != nil {
		return false, constants.BCRYPT_ERROR, ""
	}
	if !ok {
		return false, constants.PASSWORD_INCORRECT, ""
	}
	return true, constants.SUCCESS, strconv.FormatUint(uint64(user.UserId), 10)
}

// 创建用户
// @param nickname 昵称
// @param password 密码
// @param email 邮箱
// @param user_id 用户ID
// @return int 状态码
func (repo *UserRepository) CreateUser(
	ctx context.Context,
	nickname string,
	password string,
	email string,
	user_id uint,
) int {
	user := User{
		Nickname: nickname,
		Password: password,
		Email:    email,
		UserId:   user_id,
	}

	err := gorm.G[User](repo.db).Omit("search_vector").Create(ctx, &user)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return constants.EMAIL_EXISTS
	}
	if err != nil {
		return constants.DATABASE_ERROR
	}
	return constants.SUCCESS
}

// 设置用户个性签名
// @param user_id string 用户ID
// @param description string 个性签名
// @return int 状态码
func (repo *UserRepository) SetUserDescription(
	ctx context.Context,
	user_id string,
	description string,
) int {
	cnt, err := gorm.G[User](repo.db).Where("user_id = ?", user_id).Update(ctx, "description", description)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		return constants.DATABASE_ERROR
	}
	return constants.SUCCESS
}

// 设置用户学校
// @param user_id string 用户ID
// @param school string 学校
// @return int 状态码
func (repo *UserRepository) SetUserSchool(
	ctx context.Context,
	user_id string,
	school string,
) int {
	cnt, err := gorm.G[User](repo.db).Where("user_id = ?", user_id).Update(ctx, "school", school)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		return constants.DATABASE_ERROR
	}
	return constants.SUCCESS
}

// 设置用户专业
// @param user_id string 用户ID
// @param major string 专业
// @return int 状态码
func (repo *UserRepository) SetUserMajor(
	ctx context.Context,
	user_id string,
	major string,
) int {
	cnt, err := gorm.G[User](repo.db).Where("user_id = ?", user_id).Update(ctx, "major", major)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		return constants.DATABASE_ERROR
	}
	return constants.SUCCESS
}

// 设置用户状态
// @param user_id string 用户ID
// @param status int 状态
// @return int 状态码
func (repo *UserRepository) SetUserStatus(
	ctx context.Context,
	user_id string,
	status int,
) int {
	cnt, err := gorm.G[User](repo.db).Where("user_id = ?", user_id).Update(ctx, "status", status)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		return constants.DATABASE_ERROR
	}
	return constants.SUCCESS
}
