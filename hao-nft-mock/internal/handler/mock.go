package handler

import (
	"fmt"
	"hao-nft-common/response"
	"hao-nft-mock/internal/service"

	"github.com/gin-gonic/gin"
)

func SendSMS(c *gin.Context) {
	if c.GetHeader("Access-Key") != "qishuihao" {
		response.Error(c, response.CodeInvalidParam, "invalid Access-Key")
		return
	}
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
	fmt.Println("send sms success, telephone:", req.Telephone, "captcha:", req.Captcha)
	response.Success(c, nil)
}
