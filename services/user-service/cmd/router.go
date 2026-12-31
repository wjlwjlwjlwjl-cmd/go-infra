package main

import (
	"fmt"
	"go-infra/pkg/mail"
	"go-infra/pkg/postgres"
	"go-infra/pkg/redis"
	"go-infra/services/user-service/internal/handler"
	"go-infra/services/user-service/internal/repository"
	user_router "go-infra/services/user-service/internal/router"
	"go-infra/services/user-service/internal/service"

	"github.com/gin-gonic/gin"
)

func newRouter(pg_cli *postgres.PostgresClient, redis_cli *redis.RedisClient, mail_cli *mail.MailSender) *gin.Engine {
	router := gin.Default()

	fmt.Println("todo part file size limit and init of UserService")
	//router.MaxMultipartMemory = constants.MAX_PART_FILE_SIZE // 1 MB，maxpartfile 最大 1 mb

	repo := repository.UserRepository{}
	repo.Init(pg_cli.DB)
	serv := service.UserService{}
	serv.Init(&repo, redis_cli, mail_cli, nil)

	admin_handler := handler.UserHandlerAdmin{}
	admin_handler.Init(&serv)
	app_handler := handler.UserHandlerApp{}
	app_handler.Init(&serv)

	app_router := router.Group("/app")
	admin_router := router.Group("/admin")
	user_router.BindAppRouter(app_router, &app_handler)
	user_router.BindAdminRouter(admin_router, &admin_handler)
	return router
}
