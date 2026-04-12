# 接口测试指南

## 环境准备

- Go 1.21+
- MySQL 8.0+
- Redis（本地或 Docker 启动）
- RabbitMQ（待集成）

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
curl http://localhost:8080/api/seckill/list \
  -H "Authorization: Bearer <TOKEN>"
```

### 8. 抢购

需先登录获取 Token，替换 `<TOKEN>`：

```bash
curl -X POST http://localhost:8080/api/seckill/purchase \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"seckill_id":1}'
```

### 9. 健康检查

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
> DECR seckill:stock:1
(integer) 9

> SET seckill:user:1:1 1
OK
```

---

## Postman 使用

1. 新建 Collection：Secgo-Mall
2. 添加请求并配置 `Authorization: Bearer {{token}}`
3. 在 Tests 或 Pre-request Script 中提取登录接口返回的 token
4. 使用 Collection Runner 批量执行
