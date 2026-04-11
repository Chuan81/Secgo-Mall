package repository

import (
	"fmt"
	"log"

	"github.com/Chuan81/secgo-mall/config"
	"github.com/Chuan81/secgo-mall/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB 是一个全局变量，用于存储数据库连接实例
var DB *gorm.DB

// InitMySQL 初始化数据库连接
func InitMySQL() {
	dbCfg := config.GlobalConfig.Database
	// 按照 GORM 的要求拼接 MySQL DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbCfg.User, dbCfg.Password, dbCfg.Host, dbCfg.Port, dbCfg.DbName)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	log.Println("MySQL connected successfully.")

	// AutoMigrate 会根据 User 结构体自动创建或更新数据库表结构
	if err := DB.AutoMigrate(&model.User{}, &model.Product{}, &model.Seckill{}, &model.Order{}); err != nil {
		log.Fatalf("Failed to auto migrate tables: %v", err)
	}
}
