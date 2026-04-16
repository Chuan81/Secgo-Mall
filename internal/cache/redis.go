package cache

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Chuan81/secgo-mall/config"
	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client

func InitRedis() {
	rCfg := config.GlobalConfig.Redis
	Rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", rCfg.Host, rCfg.Port),
		Password: rCfg.Password,
		DB:       rCfg.DB,
	})

	ctx := context.Background()
	if err := Rdb.Ping(ctx).Err(); err != nil {
		// panic(fmt.Sprintf("Failed to connect to Redis: %v", err))
		slog.Error("redis connect failed", "error", err.Error())
	}
	// println("Connected to Redis successfully")
	slog.Info("redis connected", "host", rCfg.Host, "port", rCfg.Port)
}
