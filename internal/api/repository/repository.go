package repository

import (
	"context"
	"fmt"
	"time"

	"url-shortener/pkg/redis"

	r "github.com/redis/go-redis/v9"
)

const urlExpiration = time.Hour * 1

type ShortenerRepository interface {
	Add(ctx context.Context, original, short string) error
	Update(ctx context.Context, short, original string) error
	Delete(ctx context.Context, keys ...string) error
	Get(ctx context.Context, url string) (string, error)
	CheckCollision(ctx context.Context, short string) (int64, error)
}

type ShortenerRepositoryImpl struct {
	redis redis.RedisStore
}

func NewShortenerRepository(redis redis.RedisStore) ShortenerRepository {
	return &ShortenerRepositoryImpl{
		redis: redis,
	}
}

func (s *ShortenerRepositoryImpl) Add(ctx context.Context, original, short string) error {
	if err := s.redis.Set(ctx, original, short, urlExpiration); err != nil {
		return fmt.Errorf("failed to add a original url: %s, %v", original, err)
	}

	if err := s.redis.Set(ctx, short, original, urlExpiration); err != nil {
		return fmt.Errorf("failed to add a shorted url: %s, %v", short, err)
	}

	return nil
}

func (s *ShortenerRepositoryImpl) Update(ctx context.Context, short, original string) error {
	if err := s.redis.Set(ctx, original, short, urlExpiration); err != nil {
		return fmt.Errorf("failed to add a original url: %s, %v", original, err)
	}

	if err := s.redis.Set(ctx, short, original, urlExpiration); err != nil {
		return fmt.Errorf("failed to add a shorted url: %s, %v", short, err)
	}

	return nil
}

func (s *ShortenerRepositoryImpl) Delete(ctx context.Context, keys ...string) error {
	res, err := s.redis.Del(ctx, keys...)
	if err != nil {
		return fmt.Errorf("failed to delete keys: %s, %v", keys, err)
	}

	if res == 0 {
		return fmt.Errorf("key not found: %s", keys)
	}

	fmt.Println("Deleted records:", res)

	return nil
}

func (s *ShortenerRepositoryImpl) Get(ctx context.Context, url string) (string, error) {
	val, err := s.redis.Get(ctx, url)
	if err == r.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get url: %s, %v", url, err)
	}

	return val, nil
}

func (s *ShortenerRepositoryImpl) CheckCollision(ctx context.Context, short string) (int64, error) {
	exists, err := s.redis.Exists(ctx, short)
	if err != nil {
		return exists, fmt.Errorf("failed to check collision for short url: %s, %v", short, err)
	}

	return exists, nil
}
