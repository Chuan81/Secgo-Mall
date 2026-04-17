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

### 3.1 修改密码

登录后修改密码：

```bash
curl -X PUT http://localhost:8080/api/user/password \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"old_password":"123456","new_password":"654321"}'
```

### 4. 创建商品

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl -X POST http://localhost:8080/api/product/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"name":"iPhone 16","description":"苹果旗舰","price":8999.00,"stock":100}'
```

### 4.1 商品详情

```bash
curl http://localhost:8080/api/product/info/1 \
  -H "Authorization: Bearer <TOKEN>"
```

### 4.2 修改商品（admin）

```bash
curl -X PUT http://localhost:8080/api/product/update \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -d '{"product_id":1,"name":"iPhone 16 Pro","desc":"新配色","price":9999.00,"stock":50}'
```

### 4.3 删除商品（admin，软删除）

```bash
curl -X DELETE http://localhost:8080/api/product/delete \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -d '{"product_id":1}'
```

### 5. 查看商品列表（分页）

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl "http://localhost:8080/api/product/list?page=1&size=10" \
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

### 7. 查看进行中的秒杀活动（分页）

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl "http://localhost:8080/api/seckill/list/active?page=1&size=10" \
  -H "Authorization: Bearer <TOKEN>"
```

### 8. 查看历史秒杀活动（分页）

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl "http://localhost:8080/api/seckill/list/all?page=1&size=10" \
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

### 10. 查看我的订单（分页）

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl "http://localhost:8080/api/order/list?page=1&size=10" \
  -H "Authorization: Bearer <TOKEN>"
```

### 10.1 订单详情

```bash
curl http://localhost:8080/api/order/info/1 \
  -H "Authorization: Bearer <TOKEN>"
```

### 11. 管理员查询指定用户订单（分页）

需使用 admin 角色的 Token：

```bash
curl "http://localhost:8080/api/order/list/1?page=1&size=10" \
  -H "Authorization: Bearer <ADMIN_TOKEN>"
```

普通用户访问此接口会返回 403 Forbidden。

### 12. 模拟支付回调

```bash
curl -X POST http://localhost:8080/api/pay/callback \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"order_id":1}'
```

预期：`{"code":0,"message":"success","data":{"message":"payment confirmed"}}`

### 13. 用户取消订单

先下新订单（order_id=2），再取消：

```bash
curl -X POST http://localhost:8080/api/order/cancel \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"order_id":2}'
```

预期：`{"code":0,"message":"success","data":{"message":"order canceled"}}`

### 14. 管理员退款

设置 admin 后退款：

```sql
UPDATE `user` SET role='admin' WHERE username='testuser';
```

```bash
curl -X POST http://localhost:8080/api/order/refund \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"order_id":1}'
```

预期：`{"code":0,"message":"success","data":{"message":"refund success"}}`

### 15. 健康检查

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

## Phase 6 边界情况

| 操作 | 对象 | 预期错误 |
|---|---|---|
| 取消已支付订单 | order_id=1 | `only unpay order can be canceled` |
| 支付已取消订单回调 | order_id=2 | `order already paid` |
| 退款未支付订单 | order_id=2 | `only paid order can be refunded` |
| 退款已退款订单 | order_id=1 | `only paid order can be refunded` |
| 普通用户取消他人订单 | order_id=3 属于其他用户 | `permisson denied` |

> 定时取消每分钟执行，扫描 status=0 且 updated_at 超过 1 分钟的订单自动设为已取消。

---

## 限流验证

抢购接口已启用限流（每用户每秒最多 5 次），可使用 hey 或 Postman 批量请求验证：

```bash
# 连续发送 10 次抢购请求，预期：前 5 次成功，后 5 次返回 429
hey -n 10 -m POST -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"seckill_id":1}' \
  http://localhost:8080/api/seckill/purchase
```

超过阈值的请求会收到：

```json
{
    "code": 429,
    "message": "too many requests, please try again later"
}
```

服务日志中也会打印限流触发记录：

```json
{"time":"...","level":"WARN","msg":"rate limit triggered","uid":1,"key":"ratelimit:user:1","count":6}
```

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
1.  POST /api/user/register              → 注册用户
2.  POST /api/user/login                 → 登录获取 Token
3.  PUT  /api/user/password              → 修改密码
4.  POST /api/product/create             → 创建商品
5.  GET  /api/product/list?page=1&size=10              → 商品列表（分页）
6.  GET  /api/product/info/1              → 商品详情
7.  PUT  /api/product/update             → 修改商品（admin）
8.  DELETE /api/product/delete            → 删除商品（admin，软删除）
9.  POST /api/seckill/create             → 创建秒杀 + Redis 预热
10. GET  /api/seckill/list/active?page=1&size=10     → 进行中秒杀（分页）
11. GET  /api/seckill/list/all?page=1&size=10         → 历史秒杀（分页）
12. POST /api/seckill/purchase           → 抢购 + MQ 发送消息
13. GET  /api/order/list?page=1&size=10               → 用户订单列表（分页）
14. GET  /api/order/info/1               → 订单详情
15. POST /api/pay/callback               → 模拟支付回调（待支付→已支付）
16. POST /api/order/cancel               → 用户取消订单（待支付→已取消）
17. POST /api/order/refund               → 管理员退款（已支付→已退款）
18. GET  /api/order/list/1?page=1&size=10              → 管理员查用户订单
19. redis-cli GET seckill:stock:1      → 验证 Redis 库存已扣减
20. hey -n 10 ...                      → 验证限流（超量返回 429）
21. 等待1分钟                          → 验证定时取消超时订单
```
