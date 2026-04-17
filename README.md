# 🚀 高并发秒杀商城后端系统 (Secgo-Mall)

## 📖 1. 项目简介与目标

本项目是一个基于 Go 语言构建的高并发秒杀商城后端系统。系统的核心目标是解决秒杀场景下的两大核心痛点：

1. **瞬时高并发流量：** 保证系统在突发大流量下不宕机，依然保持高可用。
2. **库存超卖问题：** 保证商品库存扣减的绝对准确性，坚决杜绝超卖现象。

## 🛠️ 2. 技术栈选型与分工

系统采用分层架构设计，各组件职责明确：

- **Web 框架：** `Gin` - 提供高性能的 HTTP 路由与中间件支持。
- **ORM 框架：** `GORM` - 简化 MySQL 数据库操作与事务管理。
- **关系型数据库：** `MySQL` - 作为核心数据的最终持久化存储，保障数据最终一致性。
- **缓存与原子操作：** `Redis` - 负责接口限流、活动与库存预热，并利用 **Lua 脚本**保证扣减库存的原子性。
- **消息队列：** `RabbitMQ` - 用于异步处理订单创建，实现**削峰填谷**，保护下游数据库。
- **配置管理：** `Viper` - 支持动态读取与管理 `yaml` 配置文件。
- **无状态鉴权：** `JWT (JSON Web Token)` - 降低服务器存储 Session 的压力，实现快速鉴权。
- **密码加密：** `bcrypt` - 对用户密码进行哈希加密存储。

## 🏗️ 3. 系统架构与核心流程

### 3.1 系统分层架构

```mermaid
flowchart LR
    subgraph Entry["接入层"]
        client["用户 / App / Web"]
        nginx["Nginx 负载均衡"]
        client --> nginx
    end

    subgraph App["应用层"]
        gin["Gin 集群"]
        api["API Handler"]
        service["Service 层"]
        jwt["JWT 鉴权"]
        gin --> api
        api --> service
        gin -.-> jwt
    end

    subgraph Cache["缓存层"]
        redis["Redis 集群"]
        lua["Lua 脚本(原子扣减库存)"]
        redis -.-> lua
    end

    subgraph MQ["消息层"]
        rabbitmq["RabbitMQ"]
        worker["消费者 Worker"]
        rabbitmq --> worker
    end

    subgraph DB["持久层"]
        gorm["GORM"]
        mysql["MySQL 主从"]
        gorm --> mysql
    end

    subgraph Utils["支撑组件"]
        viper["Viper 配置"]
        logger["Logger 日志"]
        repo["Repository"]
        response["统一响应"]
        service -.-> repo
        repo -.-> gorm
    end

    nginx --> gin
    gin --> redis
    gin --> rabbitmq
    worker --> gorm
    worker --> redis
    gin -.-> response
```

- **接入层：** Nginx 负载均衡
- **应用层：** Gin 集群（限流、鉴权、业务路由）
- **缓存层：** Redis 集群（库存扣减、防刷、分布式锁）
- **消息层：** RabbitMQ（订单异步排队）
- **持久层：** MySQL 主从架构（最终落库）

### 3.2 核心秒杀时序图

```mermaid
sequenceDiagram
    participant User as 用户
    participant Gin as Gin 应用层
    participant Redis as Redis (预扣库存)
    participant MQ as RabbitMQ (排队)
    participant Worker as 消费者 (后台)
    participant MySQL as MySQL (落库)

    User->>Gin: 1. 发起秒杀请求
    Gin->>Gin: 2. JWT 鉴权 & 限流拦截
    Gin->>Redis: 3. 执行 Lua 脚本(查库存+扣减)
    alt 库存不足或已抢购
        Redis-->>Gin: 返回失败
        Gin-->>User: 提示"秒杀失败/已罄"
    else 扣减成功
        Redis-->>Gin: 返回成功
        Gin->>MQ: 4. 发送【创建订单】消息
        Gin-->>User: 5. 提示"排队中，请稍候"
    end

    MQ->>Worker: 6. 异步消费消息
    Worker->>MySQL: 7. 开启事务：扣真实库存 + 创订单
    MySQL-->>Worker: 8. 事务提交成功
    Worker->>Redis: 9. 更新订单状态为"已完成"
    User->>Gin: 10. 轮询查询订单状态
    Gin-->>User: 11. 返回"抢购成功"及支付链接
```

## 🔐 4. 核心难点与解决方案

### 4.1 如何防止超卖？

**方案：Redis + Lua 脚本**。不在数据库层面做并发扣减，而是在活动开始前将库存预热到 Redis。用户请求到达时，使用 Lua 脚本在 Redis 中单线程原子化执行"检查是否已购买 -> 检查库存 -> 扣减库存 -> 加入购买记录"这四个步骤，彻底阻断超卖可能。

### 4.2 如何应对瞬时高并发请求保护数据库？

**方案：RabbitMQ 削峰填谷**。应用层只负责在 Redis 中扣减缓存库存，一旦成功，不立即写库，而是将订单信息扔进 RabbitMQ 后立即给用户返回"排队中"。后台消费者按照数据库能承受的速率平滑拉取消息并执行写库操作。

### 4.3 如何防止恶意刷单？

**方案：Gin 中间件 + Redis 限流**。

1. **隐藏秒杀接口：** 秒杀开始前接口随机动态生成。
2. **频次限制：** 针对单用户 ID 和单 IP，利用 Redis 令牌桶/固定窗口算法，限制每秒访问次数（例如限制 1秒/5次）。

## 🔑 5. 权限控制（RBAC）

### 5.1 角色定义

| 角色 | 标识 | 说明 |
|---|---|---|
| 管理员 | `admin` | 拥有所有权限，可创建商品、创建秒杀活动、管理订单 |
| 普通用户 | `user` | 只能操作自己的资源（抢购、查询自己的订单） |

### 5.2 权限矩阵

| 接口 | admin | user |
|---|---|---|
| `POST /api/user/register` | ✅ | ✅ |
| `POST /api/user/login` | ✅ | ✅ |
| `GET /api/user/info` | ✅ | ✅（只能查自己） |
| `POST /api/product/create` | ✅ | ❌ |
| `GET /api/product/list` | ✅ | ✅ |
| `POST /api/seckill/create` | ✅ | ❌ |
| `GET /api/seckill/list/active` | ✅ | ✅ |
| `GET /api/seckill/list/all` | ✅ | ❌ |
| `POST /api/seckill/purchase` | ✅ | ✅ |
| `GET /api/order/list` | ✅ | ✅（只能查自己） |
| `GET /api/order/info/:id` | ✅ | ✅（只能查自己） |
| `GET /api/order/list/:user_id` | ✅（可查任意用户） | ❌ |
| `POST /api/order/cancel` | ✅（只能取消自己的） | ✅（只能取消自己的） |
| `POST /api/order/refund` | ✅ | ❌ |
| `POST /api/pay/callback` | ✅ | ✅ |
| `GET /api/product/info/:id` | ✅ | ✅ |
| `PUT /api/product/update` | ✅ | ❌ |
| `DELETE /api/product/delete` | ✅ | ❌ |
| `PUT /api/user/password` | ✅ | ✅（只能改自己） |

### 5.3 实现方案

在 `model/user.go` 中新增 `Role` 字段，默认值为 `user`，管理员通过数据库直接修改。

新增 `middleware/rbac.go` 中间件，拦截需要管理员权限的接口。

```go
// 示例：只有 admin 能创建商品
protected.POST("/product/create", middleware.RequireAdmin(), handlers.CreateProduct)
```

## 📁 6. 项目目录结构

```
Secgo-Mall/
├── cmd/
│   └── secgo-mall/
│       └── main.go              # 应用程序启动入口
├── config/
│   ├── config.go                # Viper 配置初始化
│   ├── config.yaml              # 配置文件（包含敏感信息，不提交）
│   └── config.example.yaml      # 配置模板（供开发者复制使用）
├── internal/
│   ├── api/
│   │   └── handlers/
│   │       ├── user.go          # 用户接口处理函数（Register / Login）
│   │       ├── product.go       # 商品接口处理函数
│   │       ├── seckill.go       # 秒杀接口处理函数
│   │       ├── order.go         # 订单接口处理函数
│   │       └── dto/
│   │           ├── user.go      # 用户相关请求结构体
│   │           ├── product.go   # 商品相关请求结构体
│   │           ├── seckill.go   # 秒杀相关请求结构体
│   │           └── order.go     # 订单相关请求结构体
│   ├── cache/
│   │   ├── redis.go             # Redis 初始化与连接管理
│   │   └── seckill.go           # 秒杀库存操作（预热、Lua 脚本扣减）
│   ├── middleware/
│   │   ├── auth.go              # JWT 鉴权中间件
│   │   ├── rbac.go              # RBAC 权限中间件
│   │   ├── ratelimit.go         # 限流中间件
│   │   └── trace.go             # TraceID 链路追踪中间件
│   ├── model/
│   │   ├── user.go              # 用户数据模型
│   │   ├── product.go           # 商品数据模型
│   │   ├── seckill.go           # 秒杀活动数据模型
│   │   └── order.go             # 订单数据模型
│   ├── mq/
│   │   ├── rabbitmq.go         # RabbitMQ 初始化连接
│   │   ├── producer.go         # 消息生产者（发送订单消息）
│   │   ├── consumer.go         # 消息消费者（异步创建订单）
│   │   └── message.go          # 订单消息结构体
│   ├── repository/
│   │   ├── mysql.go             # MySQL 初始化与连接管理
│   │   ├── user.go              # 用户数据访问层
│   │   ├── product.go          # 商品数据访问层
│   │   ├── seckill.go          # 秒杀数据访问层
│   │   └── order.go           # 订单数据访问层
│   └── service/
│       ├── user.go              # 用户业务逻辑层（注册、登录）
│       ├── product.go          # 商品业务逻辑层
│       ├── seckill.go          # 秒杀业务逻辑层
│       └── order.go            # 订单业务逻辑层
├── pkg/
│   ├── jwtx/
│   │   └── jwt.go               # JWT 生成与解析工具
│   ├── response/
│   │   └── response.go          # 统一 API 响应格式封装
│   └── snowflake/
│       └── snowflake.go        # 雪花算法 ID 生成器
├── docs/
│   └── api-test.md              # 接口测试指南
├── go.mod
├── go.sum
├── README.md
└── Secgo-Mall.md                # 项目设计文档
```

## 📊 7. 数据模型

### ER 图

```mermaid
erDiagram
    USER ||--o{ ORDER : "下单"
    PRODUCT ||--o{ SECKILL : "举办活动"
    PRODUCT ||--o{ ORDER : "包含"
    SECKILL ||--o{ ORDER : "生成"

    USER {
        uint uid PK "用户ID"
        string username "用户名"
        string email "邮箱"
        string phone "手机号"
        string password "密码（bcrypt加密）"
        string role "角色（admin/user）"
        datetime created_at "注册时间"
    }

    PRODUCT {
        uint product_id PK "商品ID"
        string name "商品名称"
        text description "商品描述"
        decimal price "商品价格"
        int stock "商品库存"
        datetime created_at "创建时间"
        datetime deleted_at "软删除时间（非空表示已删除）"
    }

    SECKILL {
        uint seckill_id PK "秒杀ID"
        uint product_id FK "关联商品ID"
        string name "秒杀活动名称"
        decimal price "秒杀价格"
        int stock "秒杀库存"
        datetime start_time "开始时间"
        datetime end_time "结束时间"
        int status "状态（0=未开始 1=进行中 2=已结束）"
        datetime created_at "创建时间"
        datetime deleted_at "软删除时间（非空表示已删除）"
    }

    ORDER {
        uint order_id PK "订单ID（雪花算法生成）"
        uint user_id FK "用户ID"
        uint product_id FK "商品ID"
        uint seckill_id FK "秒杀ID"
        decimal amount "订单金额"
        int status "状态（0=待支付 1=已支付 2=已取消 3=已退款）"
        datetime created_at "创建时间"
        datetime updated_at "更新时间"
    }
```

### 秒杀活动状态机

```mermaid
stateDiagram-v2
    [*] --> 未开始: 创建活动
    未开始 --> 进行中: 到达开始时间
    进行中 --> 已结束: 到达结束时间
    已结束 --> [*]
```

### 订单状态机

```mermaid
stateDiagram-v2
    [*] --> 待支付
    待支付 --> 已支付: 支付成功
    待支付 --> 已取消: 用户取消 / 超时未支付
    已支付 --> 已退款: 管理员退款
    已支付 --> [*]: 完成后归档
    已取消 --> [*]: 归档
    已退款 --> [*]: 归档
```

## 🚀 8. 已完成功能

| 功能 | 接口/模块 | 说明 |
|---|---|---|
| 用户注册 | `POST /api/user/register` | 用户名/邮箱/手机号去重 + bcrypt 加密密码 |
| 用户登录 | `POST /api/user/login` | 用户名 + bcrypt 验证 + JWT Token |
| 鉴权中间件 | `internal/middleware/auth.go` | Bearer Token 解析，用户信息注入 Context |
| 创建商品 | `POST /api/product/create` | 商品创建入库 |
| 商品列表 | `GET /api/product/list` | 获取商品列表 |
| 创建秒杀 | `POST /api/seckill/create` | 创建秒杀活动，自动根据时间设状态，Redis 库存预热 |
| 秒杀列表 | `GET /api/seckill/list/active` | 获取进行中的秒杀活动（status=1） |
| 历史秒杀列表 | `GET /api/seckill/list/all` | 获取所有秒杀活动 |
| 抢购 | `POST /api/seckill/purchase` | Lua 脚本原子扣减 Redis 库存 + MQ 异步下单 |
| 订单列表 | `GET /api/order/list` | 获取当前用户订单列表 |
| Redis 连接 | `internal/cache/redis.go` | go-redis/v9 客户端初始化 |
| 库存预热 | `internal/cache/seckill.go` | `PreloadStock` 将库存写入 Redis |
| Lua 原子扣减 | `internal/cache/seckill.go` | `DeductStock` Lua 脚本保证扣减原子性 |
| RabbitMQ 连接 | `internal/mq/rabbitmq.go` | AMQP 连接初始化 |
| MQ 生产者 | `internal/mq/producer.go` | `SendOrderMessage` 发送订单消息 |
| MQ 消费者 | `internal/mq/consumer.go` | 异步消费消息，创建订单（带事务） |
| 健康检查 | `GET /ping` | 服务可用性验证 |
| RBAC 权限中间件 | `internal/middleware/rbac.go` | admin/user 角色区分，403 Forbidden |
| 限流中间件 | `internal/middleware/ratelimit.go` | Redis INCR 滑动窗口，每用户每秒限次 |
| 结构化日志 | `log/slog` | Go 1.21 内置 JSON 日志，Redis/RabbitMQ 连接日志 |
| 模拟支付回调 | `POST /api/pay/callback` | 订单状态从待支付→已支付 |
| 用户取消订单 | `POST /api/order/cancel` | 订单状态从待支付→已取消 |
| 管理员退款 | `POST /api/order/refund` | 订单状态从已支付→已退款 |
| 定时取消超时订单 | `service.TimeoutCancelJob` | 每分钟扫待支付超1分钟订单并取消 |
| 分页查询 | 所有列表接口 | Page/Size 参数，Limit+Offset 避免全表扫描 |
| 商品详情 | `GET /api/product/info/:id` | 获取单个商品完整信息 |
| 修改商品 | `PUT /api/product/update` | admin 修改名称/描述/价格/库存 |
| 删除商品 | `DELETE /api/product/delete` | admin 软删除，GORM 自动过滤已删除记录 |
| 订单详情 | `GET /api/order/info/:id` | 用户只能查自己，admin 可查任意 |
| 修改密码 | `PUT /api/user/password` | 校验旧密码后 bcrypt 更新 |
| TraceID 中间件 | `internal/middleware/trace.go` | UUID 链路追踪，X-Trace-ID 响应头 |
| 优雅启停 | `cmd/secgo-mall/main.go` | SIGINT/SIGTERM 捕获，Shutdown 5s 超时 |
| MQ 消费者重试上限 | `internal/mq/consumer.go` | 最多重试 3 次，超限丢弃 |
| 雪花算法订单号 | `pkg/snowflake/snowflake.go` | 64bit ID，防信息泄露 + 分库分表支持 |
| GORM 闭包事务 | `internal/mq/consumer.go` | 自动 Panic Recover，防止数据库连接泄露 |

## 🔧 9. 快速启动

详细接口测试请查阅：[接口测试指南](docs/api-test.md)

## 🗺️ 10. 开发路线图

- [x] **Phase 1** — 用户模块（Register / Login / JWT）
- [x] **Phase 2** — Redis 集成（连接、库存预热、Lua 脚本）
- [x] **Phase 3** — 秒杀核心（商品管理、秒杀活动、抢购接口）
- [x] **Phase 4** — RabbitMQ + 订单模块（异步下单、事务落库）
- [x] **Phase 5** — 防护与工具（限流中间件、日志组件）
- [x] **Phase 6** — 订单与支付（支付回调、取消、退款、定时取消）
- [x] **Phase 7** — 收尾优化（雪花算法、优雅启停、TraceID、分页、软删除）
