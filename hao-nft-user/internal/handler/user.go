package handler

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"hao-nft-common/database"
	"hao-nft-user/internal/api"
	"hao-nft-user/internal/model"
	"math/big"
	"strconv"
	"time"

	"hao-nft-common/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// captchaKey is the prefix for storing captcha in Redis
const captchaKey string = "user:captcha:"

// loginTokenKey is the prefix for storing login tokens in Redis
const loginTokenKey string = "user:token:"

type RegisterRequest struct {
	Telephone string `json:"telephone" form:"telephone" binding:"required"`
	Captcha   string `json:"captcha" form:"captcha" binding:"required"`
	Password  string `json:"password" form:"password" binding:"required"`
}

func RegisterUserRoutes(c *gin.Context) {
	var req RegisterRequest
	err := c.ShouldBind(&req)
	if err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}
	fmt.Printf("RegisterUserRoutes req: %+v\n", req)
	// 校验手机验证码
	captcha, err := database.RDB.Get(c, captchaKey+req.Telephone).Result()
	if err == redis.Nil {
		response.Error(c, response.CodeInvalidParam, "Captcha expired or not found")
		return
	} else if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	if captcha != req.Captcha {
		response.Error(c, response.CodeInvalidParam, "Invalid captcha")
		return
	}
	err = database.RDB.Del(c, captchaKey+req.Telephone).Err()
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	_, err = gorm.G[model.User](database.DB).Where("telephone = ? and deleted = 0", req.Telephone).First(c)
	// 检查用户是否已存在
	if err == nil { // First、Take、Last 方法在没有找到记录时会返回 gorm.ErrRecordNotFound 错误
		response.Error(c, response.CodeInvalidParam, "User already exists")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	err = gorm.G[model.User](database.DB).Create(c, &model.User{
		Telephone:    req.Telephone,
		PasswordHash: string(hashedPassword),
		State:        model.UserStateINIT, // 设置初始状态为未实名认证
	})
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	response.Success(c, nil)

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
	err = database.RDB.Set(c, captchaKey+telephone, captcha.String(), time.Duration(5*time.Minute)).Err()
	if err != nil {
		response.Error(c, response.CodeInternalErr, "Failed to store captcha")
		return
	}
	// 发送验证码到用户的手机号码
	err = api.SendSms(c, telephone, captcha.String())
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	response.Success(c, nil)
}

type LoginRequest struct {
	Telephone string `json:"telephone" form:"telephone" binding:"required"`
	Password  string `json:"password" form:"password" binding:"required"`
}
type LoginResponse struct {
	Token  string `json:"token"`
	UserId string `json:"userId"`
}

func Login(c *gin.Context) {
	var req LoginRequest
	err := c.ShouldBind(&req)
	if err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}
	user, err := gorm.G[model.User](database.DB).Where("telephone = ? and deleted = 0", req.Telephone).First(c)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, response.CodeInvalidParam, "User not found")
			return
		}
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	if user.State == model.UserStateFrozen {
		response.Error(c, response.CodeInvalidParam, "User account is frozen")
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		response.Error(c, response.CodeInvalidParam, "Incorrect password")
		return
	}
	// 生成登录token，存到redis
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		response.Error(c, response.CodeInternalErr, "Failed to generate token")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	if _, err = database.RDB.Set(c, loginTokenKey+token, user.ID, time.Hour*24*7).Result(); err != nil { // token有效期7天
		response.Error(c, response.CodeInternalErr, "Failed to generate token")
		return
	}
	response.Success(c, LoginResponse{
		Token:  token,
		UserId: strconv.FormatUint(user.ID, 10),
	})
}
