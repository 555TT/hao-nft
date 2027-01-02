package app

import (
	"hao-nft-goods/internal/components"
	"hao-nft-goods/internal/handler"

	"github.com/gin-gonic/gin"
)

func NewServer() *gin.Engine {
	server := gin.Default()
	if err := server.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	collectionRouter := server.Group("/collection")
	collectionRouter.GET("/list", handler.CollectionList)
	collectionRouter.GET("/info", handler.CollectionInfo)
	collectionRouter.GET("/held-collections", components.ValidationLogin, handler.HeldCollections) // 用户持有的藏品
	return server
}
