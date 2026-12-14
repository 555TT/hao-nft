package handler

import (
	"hao-nft-common/response"
	"hao-nft-mock/internal/service"

	"github.com/gin-gonic/gin"
)

func SendSMS(c *gin.Context) {
	var req SendSMSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}

	err := service.SendSMS(req.Telephone, req.Captcha)
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	response.Success(c, nil)
}
