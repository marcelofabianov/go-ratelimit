package storage

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(addr, password string, db int) *RedisStorage {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisStorage{client: client}
}

func (s *RedisStorage) Increment(key string, window time.Duration) (int, error) {
	script := `
        local current = redis.call('INCR', KEYS[1])
        if tonumber(current) == 1 then
            redis.call('EXPIRE', KEYS[1], ARGV[1])
        end
        return current
    `
	result, err := s.client.Eval(context.Background(), script, []string{key}, int(window.Seconds())).Result()
	if err != nil {
		return 0, err
	}
	return int(result.(int64)), nil
}

func (s *RedisStorage) IsBlocked(key string) (bool, time.Duration, error) {
	ttl, err := s.client.TTL(context.Background(), key).Result()
	if err != nil {
		if err == redis.Nil {
			return false, 0, nil
		}
		return false, 0, err
	}

	if ttl > 0 {
		return true, ttl, nil
	}

	return false, 0, nil
}

func (s *RedisStorage) Block(key string, ttl time.Duration) error {
	return s.client.Set(context.Background(), key, "blocked", ttl).Err()
}