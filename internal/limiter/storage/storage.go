package storage

import "time"

type Storage interface {
	Increment(key string, window time.Duration) (int, error)
	IsBlocked(key string) (bool, time.Duration, error)
	Block(key string, ttl time.Duration) error
}
