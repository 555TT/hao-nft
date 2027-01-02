package components

import (
	"errors"
	"hao-nft-common/database"
	"hao-nft-common/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// loginTokenKey is the prefix for storing login tokens in Redis
const loginTokenKey string = "user:token:"

func ValidationLogin(c *gin.Context) {
	loginToken := c.GetHeader("Authorization")
	if loginToken == "" {
		c.Abort()
		response.Error(c, response.CodeInvalidParam, "Authorization header is required")
		return
	}
	userId, err := database.RDB.Get(c, loginTokenKey+loginToken).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			response.Error(c, response.CodeNotLogin, "please login first")
		} else {
			response.Error(c, response.CodeInternalErr, err.Error())
		}
		c.Abort()
		return
	}
	c.Set("userId", userId)
}
