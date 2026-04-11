package cache

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

// StockKey 生成秒杀库存的Redis Key
func StockKey(seckillId int) string {
	return fmt.Sprintf("seckill:stock:%d", seckillId)
}

// UserBuyKey 生成用户购买记录的Redis Key
func UserBuyKey(seckillId int, userId uint) string {
	return fmt.Sprintf("seckill:user:%d:%d", seckillId, userId)
}

// PreloadStock 预加载秒杀库存到Redis
func PreloadStock(seckillId int, stock int) error {
	return Rdb.Set(ctx, StockKey(seckillId), stock, 0).Err() // 设置一个过期时间，防止库存数据长时间占用Redis
}

// DeductStock 扣减秒杀库存，返回是否成功(Lua脚本保证原子性)
var deductStockScript = redis.NewScript(`
local stock = redis.call("GET", KEYS[1])
if not stock then
	return -1 -- 库存不存在
end
if tonumber(stock) <= 0 then
	return 0 -- 库存不足
end
redis.call("DECR", KEYS[1])
return 1 -- 扣减成功
`)

// DeductStock 扣减秒杀库存，返回是否成功
func DeductStock(seckillId int) (int, error) {
	result, err := deductStockScript.Run(ctx, Rdb, []string{StockKey(seckillId)}).Int()
	if err != nil {
		return -1, err // 处理Redis错误
	}
	return result, nil // -1: 库存不存在, 0: 库存不足, 1: 扣减成功
}
