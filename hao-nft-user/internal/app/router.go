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
	userRouter.GET("sendcaptcha", handler.SendCaptcha)      // 发送验证码
	userRouter.POST("register", handler.RegisterUserRoutes) // 用户注册
	userRouter.POST("login", handler.Login)                 // 用户登录
	return server
}
