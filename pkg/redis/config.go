package redis

import (
	"context"
	"fmt"
	"time"

	"url-shortener/internal/api/config"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	Client *redis.Client
}

func NewRedis(cfg *config.Config) (*Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: "",
		DB:       0,
	})

	return &Client{
		Client: client,
	}, nil
}

func (c *Client) Close() error {
	return c.Client.Close()
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.Client.Ping(ctx).Result()

	return err
}

// RedisStore defines a small, test-friendly interface used by repository code.
type RedisStore interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Del(ctx context.Context, keys ...string) (int64, error)
	Exists(ctx context.Context, keys ...string) (int64, error)
}

// Set wraps the underlying redis.Client Set call and returns an error.
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.Client.Set(ctx, key, value, expiration).Err()
}

// Get wraps the underlying redis.Client Get call and returns the value and error.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.Client.Get(ctx, key).Result()
}

// Del wraps the underlying redis.Client Del call and returns the number of deleted keys and error.
func (c *Client) Del(ctx context.Context, keys ...string) (int64, error) {
	return c.Client.Del(ctx, keys...).Result()
}

// Exists wraps the underlying redis.Client Exists call and returns the number of existing keys and error.
func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.Client.Exists(ctx, keys...).Result()
}
