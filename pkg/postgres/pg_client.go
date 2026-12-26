package postgres

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var dsn_template string = "host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai"

type PostgresClient struct {
	DB *gorm.DB
}

// Init 初始化数据库连接
// @param host 数据库主机
// @param user 数据库用户名
// @param password 数据库密码
// @param dbname 数据库名称
// @param port 数据库端口
// @return *gorm.DB 数据库连接
// @return error 错误信息
func (p *PostgresClient) Init(
	host string,
	user string,
	password string,
	dbname string,
	port uint,
) error {
	dsn := fmt.Sprintf(dsn_template, host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("gorm init fail : ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("get pg db fail: ", err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("ping db fail: ", err)
	}

	return err
}
