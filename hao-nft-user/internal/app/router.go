package app

import "github.com/gin-gonic/gin"

func NewServer() *gin.Engine {
	server := gin.Default()
	if err := server.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	userRouter := server.Group("/user")
	userRouter.POST("register")
	userRouter.GET("login")
	return server
}
