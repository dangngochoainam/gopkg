package redisclienthelper

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClientHelperConfig struct {
	Addr     string
	Password string
}

func NewRedisClientHelper(configs *RedisClientHelperConfig, options ...RedisClientHelperOption) *redis.Client {
	redisOptions := getDefaultOptions(configs)

	for _, option := range options {
		option(redisOptions)
	}
	client := redis.NewClient(redisOptions)

	status := client.Ping(context.Background())
	if status.Err() != nil {
		log.Panicf("failed to ping redis: %v", status.Err())
	}
	log.Println("connected to redis")

	return client
}

func getDefaultOptions(configs *RedisClientHelperConfig) *redis.Options {
	return &redis.Options{
		Network:  "tcp",
		Addr:     configs.Addr,
		Password: configs.Password,

		DialTimeout:        5 * time.Second,
		DialerRetries:      5,
		DialerRetryTimeout: 1 * time.Second,

		MaxRetries:      3,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,

		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,

		PoolSize:        10,
		MinIdleConns:    3,
		MaxIdleConns:    10,
		ConnMaxIdleTime: 1 * time.Minute,
	}
}
