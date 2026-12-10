package app

import (
	"hao-nft-goods/internal/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	router := gin.Default()
	if err := router.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	collectionRouter := router.Group("/collection")
	collectionRouter.GET("/list", handler.CollectionList)
	collectionRouter.GET("/info", handler.CollectionInfo)
	return router
}
