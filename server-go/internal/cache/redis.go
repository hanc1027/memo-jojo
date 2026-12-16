package cache

import (
	"net"
	"os"

	"github.com/redis/go-redis/v9"
)

// NewClient 建立 Redis client（這時還不會真的連線）
func NewClient() *redis.Client {
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")

	return redis.NewClient(&redis.Options{
		Addr: net.JoinHostPort(redisHost, redisPort),
	})
}
