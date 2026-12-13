package handler

import (
	"hao-nft-common/database"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(c *gin.Context) {
	database.RDB.Set(c, "test-key", "test-value-whr", 0)
}
