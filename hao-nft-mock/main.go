package main

import (
	"log"

	"hao-nft-mock/internal/app"
)

func main() {
	if err := app.NewRouter().Run(":8081"); err != nil {
		log.Fatal(err)
	}
}
