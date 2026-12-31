package repository

import (
	"context"
	"errors"
	"log/slog"

	"go-infra/pkg/bcrypt"
	"go-infra/pkg/constants"
	"go-infra/services/user-service/internal/common"
	"go-infra/services/user-service/internal/model"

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

// 用户概括，黑名单用户、白名单用户数目
// @param ctx context.Context 上下文
// @return common.UserOutline 用户概括
// @return int 状态码
func (repo *UserRepository) GetUserOutline(ctx context.Context) (common.UserOutline, int) {
	count_white, err := gorm.G[model.User](repo.db).Where("status = ?", 1).Count(ctx, "id")
	count_black, err := gorm.G[model.User](repo.db).Where("status = ?", 0).Count(ctx, "id")
	if err != nil {
		slog.Error("Get user outline failed", "error", err)
		return common.UserOutline{}, constants.INTERNAL_SERVER_ERROR
	}
	return common.UserOutline{
		TotalWhite: count_white,
		TotalBlack: count_black,
	}, constants.SUCCESS
}

// 获取用户列表（分页获取）
// @param ctx context.Context 上下文
// @param page int 当前页数
// @param page_size int 每页条数
// @return common.UserList 用户列表
// @return int 状态码
func (repo *UserRepository) GetUserList(ctx context.Context, page int, page_size int) (common.UserList, int) {
	users, err := gorm.G[model.User](repo.db).Limit(page_size).Offset(page_size * page).Find(ctx)
	if err != nil {
		slog.Error("Get user list failed", "error", err)
		return common.UserList{}, constants.INTERNAL_SERVER_ERROR
	}

	usre_manager_info := make([]common.UserManagerInfo, len(users))
	for i, user := range users {
		usre_manager_info[i] = common.UserManagerInfo{
			UserId:      user.UserId,
			Nickname:    user.Nickname,
			Email:       user.Email,
			Avatar:      user.Avatar,
			Description: user.Description,
			School:      user.School,
			Major:       user.Major,
			Role:        user.Role,
			CreatedAt:   user.CreatedAt,
			UpdatedAt:   user.UpdatedAt,
			Status:      user.Status,
		}
	}

	total, err := gorm.G[model.User](repo.db).Count(ctx, "id")
	if err != nil {
		slog.Error("Get user list failed", "error", err)
		return common.UserList{}, constants.INTERNAL_SERVER_ERROR
	}

	return common.UserList{
		Users:    usre_manager_info,
		Total:    total,
		Page:     page,
		PageSize: page_size,
	}, constants.SUCCESS
}

// 获取用户信息
// @param ctx context.Context 上下文
// @param user_id string 用户ID
// @return UserInfo 用户信息
// @return int 状态码
func (repo *UserRepository) GetUserInfo(ctx context.Context, user_id string) (common.UserInfo, int) {
	u, err := gorm.G[model.User](repo.db).Where("user_id = ?", user_id).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return common.UserInfo{}, constants.USER_NOT_FOUND
	}
	if err != nil {
		return common.UserInfo{}, constants.INTERNAL_SERVER_ERROR
	}

	user_info := common.UserInfo{
		UserId:      u.UserId,
		Role:        u.Role,
		Nickname:    u.Nickname,
		Email:       u.Email,
		Description: u.Description,
		School:      u.School,
		Major:       u.Major,
	}
	return user_info, constants.SUCCESS
}

// 通过昵称登录（会对黑名单用户校验，B、C 端用户通用接口）
// @param nickName string 昵称
// @param password string （带盐）密码
// @return int 状态码
// @return string 用户ID
func (repo *UserRepository) LoginByNickname(ctx context.Context, nickName string, password string, role int8) (int, string) {
	user, err := gorm.G[model.User](repo.db).Where("nickname = ?", nickName).Where("role = ?", role).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return constants.USER_NOT_FOUND, ""
	}
	if err != nil {
		slog.Error("Login by nickname failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR, ""
	}

	if user.Status == 0 {
		return constants.USER_BLACK, ""
	}

	ok, err := bcrypt.CompareSaltedPassword(password, user.Password)
	if err != nil || !ok {
		return constants.PASSWORD_INCORRECT, ""
	}

	return constants.SUCCESS, user.UserId
}

// 通过邮箱登录（会对黑名单用户校验，B、C 端用户通用接口）
// @param email string 邮箱
// @param password string （带盐）密码
// @return bool 是否成功
// @return int 状态码
// @return string 用户ID
func (repo *UserRepository) LoginByEmail(ctx context.Context, email string, password string, role int8) (int, string) {
	user, err := gorm.G[model.User](repo.db).Where("email = ?", email).Where("role = ?", role).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return constants.USER_NOT_FOUND, ""
	}
	if err != nil {
		slog.Error("Login by email failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR, ""
	}

	if user.Status == 0 {
		return constants.USER_BLACK, ""
	}

	ok, err := bcrypt.CompareSaltedPassword(password, user.Password)
	if err != nil || !ok {
		return constants.PASSWORD_INCORRECT, ""
	}
	return constants.SUCCESS, user.UserId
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
	user_id string,
	role int,
) int {
	user := model.User{
		Nickname: nickname,
		Password: password,
		Email:    email,
		UserId:   user_id,
		Role:     role,
	}

	err := gorm.G[model.User](repo.db).Omit("search_vector").Create(ctx, &user)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return constants.EMAIL_EXISTS
	}
	if err != nil {
		slog.Error("Create user failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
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
	cnt, err := gorm.G[model.User](repo.db).Where("user_id = ?", user_id).Update(ctx, "description", description)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		slog.Error("Set user description failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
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
	cnt, err := gorm.G[model.User](repo.db).Where("user_id = ?", user_id).Update(ctx, "school", school)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		slog.Error("Set user school failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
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
	cnt, err := gorm.G[model.User](repo.db).Where("user_id = ?", user_id).Update(ctx, "major", major)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		slog.Error("Set user major failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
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
	cnt, err := gorm.G[model.User](repo.db).Where("user_id = ?", user_id).Update(ctx, "status", status)
	if errors.Is(err, gorm.ErrRecordNotFound) || cnt == 0 {
		return constants.USER_NOT_FOUND
	}
	if err != nil {
		slog.Error("Set user status failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
	}
	return constants.SUCCESS
}

// 头像的设置后续搭建起文件子服务再做
