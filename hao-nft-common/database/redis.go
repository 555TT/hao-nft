package database

import (
	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func NewRedis(path string) error {
	cfg, err := load(path)
	if err != nil {
		return err
	}
	RDB = redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	return nil
}
