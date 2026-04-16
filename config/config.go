package config

import (
	"log"

	"github.com/spf13/viper"
)

// ServerConfig 映射yaml文件中的server配置
type ServerConfig struct {
	Port int    `mapstructure:"port"` // 服务运行端口
	Mode string `mapstructure:"mode"` // 服务运行模式，支持 "debug"、"release"
}

// DatabaseConfig 映射yaml文件中的database配置
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`     // 数据库主机地址
	Port     int    `mapstructure:"port"`     // 数据库端口
	User     string `mapstructure:"user"`     // 数据库用户名
	Password string `mapstructure:"password"` // 数据库密码
	DbName   string `mapstructure:"dbname"`   // 数据库名称
}

// JWTConfig 映射yaml文件中的jwt配置
type JWTConfig struct {
	Secret string `mapstructure:"secret"` // JWT签名密钥
	Expire int    `mapstructure:"expire"` // JWT过期时间
}

// RedisConfig 映射yaml文件中的redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// RabbitMQConfig 映射yaml文件中的RabbitMQ配置
type RabbitMQConfig struct {
	Host     string `mapstructure:"host"`     // RabbitMQ服务器地址
	Port     int    `mapstructure:"port"`     // 端口
	User     string `mapstructure:"user"`     // 用户名
	Password string `mapstructure:"password"` // 密码
	Vhost    string `mapstructure:"vhost"`    // 虚拟主机
}

// Config 是整个项目的配置树
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`   // 服务器相关配置
	Database DatabaseConfig `mapstructure:"database"` // 数据库相关配置
	JWT      JWTConfig      `mapstructure:"jwt"`      // JWT相关配置
	Redis    RedisConfig    `mapstructure:"redis"`    // Redis相关配置
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"` // RabbitMQ相关配置
}

// GlobalConfig 定义一个全局变量来存储加载的配置
var GlobalConfig *Config

// InitConfig 初始化Viper并加载配置文件
func InitConfig() {
	viper.SetConfigFile("config/config.yaml") // 配置文件路径
	viper.SetConfigType("yaml")               // 配置文件类型

	if err := viper.ReadInConfig(); err != nil { // 读取配置文件
		log.Fatalf("Error reading config file: %v", err)
	}

	// 将配置文件内容反序列化后映射到Config结构体,并存储在全局变量GlobalConfig中
	if err := viper.Unmarshal(&GlobalConfig); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}
}
