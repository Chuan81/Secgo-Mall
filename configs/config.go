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

// Config 是整个项目的配置树
type Config struct {
	Server ServerConfig `mapstructure:"server"` // 服务器相关配置
}

// GlobalConfig 定义一个全局变量来存储加载的配置
var GlobalConfig *Config

// InitConfig 初始化Viper并加载配置文件
func InitConfig() {
	viper.SetConfigFile("configs/config.yaml") // 配置文件路径
	viper.SetConfigType("yaml")                // 配置文件类型

	if err := viper.ReadInConfig(); err != nil { // 读取配置文件
		log.Fatalf("Error reading config file: %v", err)
	}

	// 将配置文件内容反序列化后映射到Config结构体,并存储在全局变量GlobalConfig中
	if err := viper.Unmarshal(&GlobalConfig); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}
}
