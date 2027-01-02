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

func GetUserHeldCollections(c *gin.Context, keywork string, state model.HeldCollectionState, pageNum, pageSize int) (heldCollections []model.HeldCollection, err error) {
	userId, exists := c.Get("userId")
	if !exists {
		response.Error(c, response.CodeNotLogin, "please login first")
	}
	err = database.DB.Where("user_id = ? AND name like ? AND state = ?", userId, "%"+keywork+"%", state).
		Limit(pageSize).
		Offset((pageNum - 1) * pageSize).
		Find(&heldCollections).Error
	if err != nil {
		return nil, err
	}
	return heldCollections, nil
}
