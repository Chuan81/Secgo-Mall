package mq

import (
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

// SendOrderMessage 发送订单消息到RabbitMQ
func SendOrderMessage(msg *OrderMessage) error {
	// 将订单消息反序列化为JSON
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// 发布消息到指定队列
	err = Channel.Publish(
		"",         // exchange(使用默认exchange)
		OrderQueue, // routing key(队列名)
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			ContentType:  "application/json", // 消息类型
			Body:         body,               // 消息内容
			DeliveryMode: amqp.Persistent,    // 消息持久化
		},
	)
	return err
}
