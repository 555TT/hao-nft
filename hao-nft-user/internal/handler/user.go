package handler

import (
	"crypto/rand"
	"hao-nft-common/database"
	"hao-nft-user/internal/api"
	"math/big"
	"time"

	"hao-nft-common/response"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(c *gin.Context) {
	database.RDB.Set(c, "test-key", "test-value-whr", 0)

}
func SendCaptcha(c *gin.Context) {
	telephone := c.Query("telephone")
	if telephone == "" {
		response.Error(c, response.CodeInvalidParam, "Invalid telephone number")
		return
	}
	// 生成一个随机的6位数验证码
	captcha, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		response.Error(c, response.CodeInternalErr, "Failed to generate captcha")
		return
	}
	// 将验证码存储在Redis中，设置过期时间为5分钟
	database.RDB.Set(c, "captcha", captcha.String(), time.Duration(5*time.Minute))
	// 发送验证码到用户的手机号码
	err = api.SendSms(c, telephone, captcha.String())
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	response.Success(c, nil)
}
