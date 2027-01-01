package service

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"go-infra/pkg/bcrypt"
	"go-infra/pkg/constants"
	"go-infra/pkg/jwt"
	"go-infra/pkg/mail"
	"go-infra/pkg/nacos"
	"go-infra/pkg/random"
	"go-infra/pkg/redis"
	"go-infra/services/user-service/internal/client"
	"go-infra/services/user-service/internal/common"
	"go-infra/services/user-service/internal/repository"
)

// 数据库层会返回相应的错误码，这里向上抛即可，handler 自己处理即可

type UserService struct {
	repository  *repository.UserRepository
	redis_cli   *redis.RedisClient // 用来完成缓存键设置
	mail_cli    *mail.MailSender   // 用来发送邮件
	http_client *http.Client       // 用来发送子服务间调用
	nacos_cli   *nacos.NacosClient // 服务发现
}

// 初始化服务端
func (service *UserService) Init(repository *repository.UserRepository,
	redis_cli *redis.RedisClient, mail_cli *mail.MailSender, nacos_cli *nacos.NacosClient) {
	service.repository = repository
	service.redis_cli = redis_cli
	service.mail_cli = mail_cli
	service.nacos_cli = nacos_cli
	service.http_client = &http.Client{
		Timeout: 10 * time.Second, // 过期时间设置为 10 秒
	}
}

// 获取用户概览
func (service *UserService) GetUserOutline(ctx context.Context) (common.UserOutline, int) {
	return service.repository.GetUserOutline(ctx)
}

// 获取用户列表（分页获取）
func (service *UserService) GetUserList(ctx context.Context, page int, page_size int) (common.UserList, int) {
	return service.repository.GetUserList(ctx, page, page_size)
}

// 获取用户信息
func (service *UserService) GetUserInfo(ctx context.Context, user_id string) (common.UserInfo, int) {
	return service.repository.GetUserInfo(ctx, user_id)
}

// 通过昵称登陆
func (service *UserService) LoginByNickname(ctx context.Context, nickname string, password string, role int8) (string, int) {
	code, user_id := service.repository.LoginByNickname(ctx, nickname, password, role)

	// 如果登陆成功，则签发 jwt token，并设置 redis 缓存
	if code == constants.SUCCESS {
		token, err := jwt.NewToken(user_id, constants.Role(role))
		if err != nil {
			return "", constants.INTERNAL_SERVER_ERROR
		}

		// 根据角色设置不同的 redis 缓存键
		var key string
		if role == int8(constants.ADMIN) {
			key = fmt.Sprintf(constants.ADMIN_TOKEN_KEY, user_id)
		} else if role == int8(constants.USER) {
			key = fmt.Sprintf(constants.USER_TOKEN_KEY, user_id)
		}
		exp := time.Duration(constants.TOKEN_KEY_EXPIRE) * time.Minute
		_ = service.redis_cli.Set(context.Background(), key, "", exp)
		return token, constants.SUCCESS
	} else {
		return "", code
	}
}

// 通过邮箱登陆
func (service *UserService) LoginByEmail(ctx context.Context, email string, password string, role int8) (string, int) {
	//return service.repository.LoginByEmail(email, password)
	code, user_id := service.repository.LoginByEmail(ctx, email, password, role)

	// 如果登陆成功，则签发 jwt token，并设置 redis 缓存
	if code == constants.SUCCESS {
		token, err := jwt.NewToken(user_id, constants.Role(role))
		if err != nil {
			return "", constants.INTERNAL_SERVER_ERROR
		}

		// 根据角色设置不同的 redis 缓存键
		var key string
		if role == int8(constants.ADMIN) {
			key = fmt.Sprintf(constants.ADMIN_TOKEN_KEY, user_id)
		} else if role == int8(constants.USER) {
			key = fmt.Sprintf(constants.USER_TOKEN_KEY, user_id)
		}
		exp := time.Duration(constants.TOKEN_KEY_EXPIRE) * time.Minute
		_ = service.redis_cli.Set(context.Background(), key, "", exp)
		return token, constants.SUCCESS
	} else {
		return "", code
	}
}

// 发送验证码
func (service *UserService) SendVerificationCode(ctx context.Context, email string) int {
	// 发送验证码
	code, err := random.GetRandomCode()
	if err != nil {
		slog.Error("Get verification code failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
	}
	mail_content := fmt.Sprintf("您的验证码是：%s", code)

	err = service.mail_cli.SendEmail(email, constants.SUBJECT, mail_content)
	if err != nil {
		slog.Error("Send email failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
	}

	// 在 redis 中设置缓存，10 分钟过期
	key := fmt.Sprintf(constants.VERIFICATION_CODE_KEY, email)
	exp := time.Duration(constants.VERIFICATION_CODE_KEY_EXPIRE) * time.Minute
	err = service.redis_cli.Set(context.Background(), key, code, exp)
	if err != nil {
		slog.Error("Set verification code failed", "error", err)
		return constants.INTERNAL_SERVER_ERROR
	}
	return constants.SUCCESS
}

// 创建用户
func (service *UserService) CreateUser(
	ctx context.Context,
	nickname string,
	password string,
	email string,
	verification_code string,
	role int,
) int {
	if role == int(constants.USER) {
		// 普通用户需要测试验证码是否合法
		key := fmt.Sprintf(constants.VERIFICATION_CODE_KEY, email)
		count, err := service.redis_cli.Exists(context.Background(), key)
		if err != nil {
			slog.Error("Get verification code failed", "error", err)
			return constants.INTERNAL_SERVER_ERROR
		}
		if count <= 0 {
			return constants.INVALID_VERIFICATION_CODE
		}

		// 清除 redis 中验证码
		_, err = service.redis_cli.Del(context.Background(), key)
		if err != nil {
			return constants.INTERNAL_SERVER_ERROR
		}
	}

	saltedPassword, err := bcrypt.GenerateSaltedPassword(password)
	if err != nil {
		return constants.INTERNAL_SERVER_ERROR
	}

	user_id, err := random.GetRandomId12()
	if err != nil {
		return constants.INTERNAL_SERVER_ERROR
	}

	return service.repository.CreateUser(ctx, nickname, saltedPassword, email, user_id, role)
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

// 获取用户头像上传 url
func (service *UserService) GetAvatarUploadUrl(ctx context.Context, user_id string, suffix string) (string, int) {
	var url string
	service_instance, err := service.nacos_cli.GetInstances(constants.FILE_SERVICE_NAME)
	if err != nil {
		slog.Error("Get file servIce instance failed", "error", err)
		return "", constants.SERVICE_UNAVAILABLE
	}

	// 从 nacos 完成服务发现，目前设计的是进行 http 调用，后期如果需要的话替换为 brpc
	ip := service_instance.Ip
	port := service_instance.Port

	file_id, err := random.GetRandomId16()
	if err != nil {
		slog.Error("Get file id failed", "error", err)
		return "", constants.INTERNAL_SERVER_ERROR
	}
	name := file_id + "." + suffix
	expires := constants.PRESIGNED_URL_EXPIRES

	svc_url := fmt.Sprintf(client.PresignedUpload, ip, port, name, suffix, expires)
	resp, err := service.http_client.Get(svc_url)
	if err != nil {
		slog.Error("Get presigned upload url failed", "error", err)
		return "", constants.INTERNAL_SERVER_ERROR
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.Error("Get presigned upload url failed", "status code", resp.StatusCode)
		return "", constants.INTERNAL_SERVER_ERROR
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("Read response body failed", "error", err)
		return "", constants.INTERNAL_SERVER_ERROR
	}

	// body 为响应体，此处实现解析逻辑
	_ = body


	return url, constants.SUCCESS
}
