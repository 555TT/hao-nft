package main

import (
	"hao-nft-common/database"
	"hao-nft-goods/internal/app"
)

func main() {
	if err := database.NewMySQL("conf/conf.yaml"); err != nil {
		panic(err)
	}
	if err := database.NewRedis("conf/conf.yaml"); err != nil {
		panic(err)
	}
	if err := app.NewServer().Run(":8080"); err != nil {
		panic(err)
	}
}
