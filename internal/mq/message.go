package mq

// OrderMessage 定义发送到RabbitMQ的订单消息结构
type OrderMessage struct {
	UserId     uint    `json:"user_id"`     // 用户ID
	SeckillId  uint    `json:"seckill_id"`  // 秒杀活动ID
	ProductId  uint    `json:"product_id"`  // 商品ID
	Amount     float64 `json:"amount"`      // 订单金额
	RetryCount int     `json:"retry_count"` // 重试次数
}
