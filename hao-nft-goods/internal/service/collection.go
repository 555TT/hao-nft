package service

import (
	"hao-nft-common/database"
	"hao-nft-common/response"
	"hao-nft-goods/internal/model"

	"github.com/gin-gonic/gin"
)

func GetCollectionList(state model.CollectionState, keyword string, pageNum, pageSize int) (collections []model.Collection, err error) {
	db := database.DB.Model(&model.Collection{}).Where("state = ?", state)
	if keyword != "" {
		db = db.Where("name like ?", "%"+keyword+"%")
	}
	err = db.Order("updated_at desc").
		Limit(pageSize).
		Offset((pageNum - 1) * pageSize).
		Find(&collections).Error
	if err != nil {
		return
	}
	return
}

func GetGoodsInfo(goods uint64) (collection model.Collection, err error) {
	collection.ID = uint64(goods)
	err = database.DB.First(&collection).Error
	if err != nil {
		return
	}
	return
}

func GetUserHeldCollections(c *gin.Context, keywork string, pageNum, pageSize int) error {
	userId, exists := c.Get("userId")
	if !exists {
		response.Error(c, response.CodeNotLogin, "please login first")
	}
	var heldCollections []model.HeldCollection
	err := database.DB.Where("user_id = ? AND name = ?", userId, "%"+keywork+"%").
		Limit(pageSize).
		Offset((pageNum - 1) * pageSize).
		Find(heldCollections).Error
	if err != nil {
		return err
	}
	// todo vo待转换
	return nil
}
