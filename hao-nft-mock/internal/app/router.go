package app

import (
	"hao-nft-mock/internal/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	mockRouter := r.Group("/mock")
	mockRouter.POST("/sms/send", handler.SendSMS)
	return r
}
