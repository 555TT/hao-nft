package main

import (
	"fmt"
	"hao-nft-common/database"
	"hao-nft-user/internal/app"
)

func main() {

	err := database.NewMySQL("./conf/conf.yaml")
	if err != nil {
		panic(fmt.Errorf("db启动失败: %w", err))
	}
	err = database.NewRedis("./conf/conf.yaml")
	if err != nil {
		panic(fmt.Errorf("redis启动失败: %w", err))
	}
	err = app.NewServer().Run(":8080")
	if err != nil {
		panic(fmt.Errorf("服务启动失败: %w", err))
	}
}
