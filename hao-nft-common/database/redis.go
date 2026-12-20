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
		Addr:         cfg.Redis.Addr,
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		DialTimeout:  cfg.Redis.DialTimeout,
		ReadTimeout:  cfg.Redis.ReadTimeout,
		WriteTimeout: cfg.Redis.WriteTimeout,
	})
	return nil
}
