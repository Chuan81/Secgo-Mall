package mq

import (
	"encoding/json"
	"errors"
	"log"

	"github.com/Chuan81/secgo-mall/internal/model"
	"gorm.io/gorm"
)

var DB *gorm.DB

func SetDB(db *gorm.DB) {
	DB = db
}

// StartConsumer 启动消费者
func StartConsumer() {
	// 订阅队列
	msgs, err := Channel.Consume(
		OrderQueue, // queue
		"",         // consumer
		false,      // auto-ack
		false,      // exclusive
		false,      // no-local
		false,      // no-wait
		nil,        // args
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	// 启动协程处理消息
	go func() {
		for msg := range msgs { // 处理消息
			var orderMsg OrderMessage

			// 将消息反序列化为订单消息
			if err := json.Unmarshal(msg.Body, &orderMsg); err != nil {
				log.Printf("Failed to unmarshal message: %v", err)
				msg.Nack(false, false) // 丢弃这条消息
				continue
			}

			//
			if err := CreateOrder(&orderMsg); err != nil {
				log.Printf("Failed to create order: %v", err)
				msg.Nack(false, true) // 重新入队，稍后重试
				continue
			}

			msg.Ack(false) // 确认消息处理成功
			log.Printf("Order created: user=%d, seckill=%d", orderMsg.UserId, orderMsg.SeckillId)
		}
	}()
}

// CreateOrder 消费者调用，创建订单(带事务)
func CreateOrder(msg *OrderMessage) error {
	// 开启事务，保证库存扣减和订单创建原子性
	tx := DB.Begin()

	// 扣减商品真实库存(乐观锁，防止超卖)
	// 条件: product_id匹配 且 stock > 0
	result := tx.Model(&model.Product{}).
		Where("product_id = ? AND stock > 0", msg.ProductId).
		Update("stock", gorm.Expr("stock - 1"))
	if result.Error != nil {
		tx.Rollback()
		return result.Error
	}
	if result.RowsAffected == 0 {
		tx.Rollback()
		return errors.New("stock not enough")
	}

	// 创建订单
	order := &model.Order{
		UserId:    msg.UserId,
		ProductId: msg.ProductId,
		SeckillId: msg.SeckillId,
		Amount:    msg.Amount,
		Status:    0, // 待支付
	}
	if err := tx.Create(order).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 提交事务
	return tx.Commit().Error
}
