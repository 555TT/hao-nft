package app

import (
	"hao-nft-user/internal/handler"

	"github.com/gin-gonic/gin"
)

func NewServer() *gin.Engine {
	server := gin.Default()
	if err := server.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	userRouter := server.Group("/user")
	userRouter.GET("sendcaptcha", handler.SendCaptcha)
	userRouter.POST("register", handler.RegisterUserRoutes)
	userRouter.GET("login")
	return server
}
