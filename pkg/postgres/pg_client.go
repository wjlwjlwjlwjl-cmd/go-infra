package postgres

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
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
// @param dryRun 是否只打印建表sql
// @return *gorm.DB 数据库连接
// @return error 错误信息
func (p *PostgresClient) Init(
	host string,
	user string,
	password string,
	dbname string,
	port uint,
	dryRun bool,
) error {
	dsn := fmt.Sprintf(dsn_template, host, user, password, dbname, port)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		DryRun:         dryRun,
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	if err := sqlDB.Ping(); err != nil {
		return err
	}

	p.DB = db
	return nil
}

// 自动导入表结构（行内的修改不会同步，新增的行、列会进行同步）
func (p *PostgresClient) TBMigrate(v any) error {
	if err := p.DB.AutoMigrate(v); err != nil {
		return err
	}
	return nil
}
