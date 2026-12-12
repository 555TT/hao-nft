package main

import "hao-nft-user/internal/infra/database"

func main() {
	err := database.NewMySQL("./conf/conf.yaml")
	if err != nil {
		panic("db启动失败")
	}
}
