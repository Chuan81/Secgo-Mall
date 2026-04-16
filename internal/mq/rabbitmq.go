package mq

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/Chuan81/secgo-mall/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

var Conn *amqp.Connection
var Channel *amqp.Channel

// OrderQueue 订单队列名称
const OrderQueue = "order_queue"

// InitRabbitMQ 初始化RabbitMQ连接和通道
func InitRabbitMQ() {
	rCfg := config.GlobalConfig.RabbitMQ // 读取config文件
	// 拼接AMQP连接URL
	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/%s",
		rCfg.User,
		rCfg.Password,
		rCfg.Host,
		rCfg.Port,
		rCfg.Vhost,
	)

	var err error
	// 建立TCP连接
	Conn, err = amqp.Dial(url)
	if err != nil {
		// 原：panic("RabbitMQ connection error:" + err.Error())
		slog.Error("RabbitMQ connection error", "error", err.Error())
		os.Exit(1)
	}

	// 创建一个Channel(相当于socket连接，用于收发消息)
	Channel, err = Conn.Channel()
	if err != nil {
		panic("RabbitMQ channel error:" + err.Error())
	}

	// 声明一个持久化队列(如不存在自动创建)
	_, err = Channel.QueueDeclare(
		OrderQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		panic("RabbitMQ queue declare error:" + err.Error())
	}

	// 原: println("RabbitMQ connected successful")
	slog.Info("RabbitMQ connected successful",
		"host", rCfg.Host,
		"port", rCfg.Port,
		"vhost", rCfg.Vhost,
	)
}
