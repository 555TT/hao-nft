package database

import (
	"time"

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
		DialTimeout:  time.Duration(cfg.Redis.DialTimeout) * time.Millisecond,
		ReadTimeout:  time.Duration(cfg.Redis.ReadTimeout) * time.Millisecond,
		WriteTimeout: time.Duration(cfg.Redis.WriteTimeout) * time.Millisecond,
	})
	return nil
}
