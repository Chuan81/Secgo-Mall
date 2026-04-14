# 接口测试指南

## 环境准备

- Go 1.21+
- MySQL 8.0+
- Redis（本地或 Docker 启动）
- RabbitMQ（本地或 Docker 启动，默认端口 5672）

## 快速启动

```bash
# 复制配置模板
cp config/config.example.yaml config/config.yaml

# 编辑 config/config.yaml，填写数据库密码等配置

go mod tidy
go run cmd/secgo-mall/main.go
```

---

## 接口测试

### 1. 用户注册

```bash
curl -X POST http://localhost:8080/api/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","email":"admin@secgo.com","phone":"+8613800000000","password":"admin123"}'
```

### 2. 用户登录

```bash
curl -X POST http://localhost:8080/api/user/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
```

### 3. 访问受保护接口

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl http://localhost:8080/api/user/info \
  -H "Authorization: Bearer <TOKEN>"
```

### 4. 创建商品

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl -X POST http://localhost:8080/api/product/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"name":"iPhone 16","description":"苹果旗舰","price":8999.00,"stock":100}'
```

### 5. 查看商品列表

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl http://localhost:8080/api/product/list \
  -H "Authorization: Bearer <TOKEN>"
```

### 6. 创建秒杀活动

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl -X POST http://localhost:8080/api/seckill/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"product_id":1,"name":"iPhone 16 秒杀","price":1.00,"stock":10,"start_time":1744502400,"end_time":1744588800}'
```

> 注意：`start_time` 和 `end_time` 为 Unix 时间戳（秒），需确保活动时间为未来。

### 7. 查看进行中的秒杀活动

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl http://localhost:8080/api/seckill/list/active \
  -H "Authorization: Bearer <TOKEN>"
```

### 8. 查看历史秒杀活动

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl http://localhost:8080/api/seckill/list/all \
  -H "Authorization: Bearer <TOKEN>"
```

### 9. 抢购

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl -X POST http://localhost:8080/api/seckill/purchase \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"seckill_id":1}'
```

### 10. 查看我的订单

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl http://localhost:8080/api/order/list \
  -H "Authorization: Bearer <TOKEN>"
```

### 11. 健康检查

无需鉴权：

```bash
curl http://localhost:8080/ping
```

---

## Redis 验证

秒杀创建后，可通过 Redis CLI 验证库存预热：

```bash
redis-cli
> GET seckill:stock:1
"10"

> GET seckill:user:1:1
(nil)  # 暂无购买记录
```

抢购成功后：

```bash
> GET seckill:stock:1
"9"  # 库存已由 Lua 脚本自动扣减
```

---

## Postman 使用

1. 新建 Collection：Secgo-Mall
2. 添加请求并配置 `Authorization: Bearer {{token}}`
3. 在 Tests 或 Pre-request Script 中提取登录接口返回的 token
4. 使用 Collection Runner 批量执行

---

## RabbitMQ 验证

抢购成功后，可通过 RabbitMQ 管理界面验证消息：

```
http://localhost:15672
用户名: guest
密码: guest
```

查看 `order_queue` 队列，确认消息已被消费者处理。

---

## MySQL 验证

查看 `order` 表，确认订单已落库：

```sql
SELECT * FROM `order` WHERE user_id = 1;
```

---

## 完整测试流程

```
1. POST /api/user/register        → 注册用户
2. POST /api/user/login           → 登录获取 Token
3. POST /api/product/create       → 创建商品
4. GET  /api/product/list         → 验证商品创建
5. POST /api/seckill/create       → 创建秒杀 + Redis 预热
6. GET  /api/seckill/list/active  → 验证秒杀列表
7. POST /api/seckill/purchase     → 抢购 + MQ 发送消息
8. GET  /api/order/list           → 验证订单（需等消费者处理）
9. redis-cli GET seckill:stock:1  → 验证 Redis 库存已扣减
```
