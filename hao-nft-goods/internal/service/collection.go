package service

import (
	"hao-nft-goods/internal/infra/database"
	"hao-nft-goods/internal/model"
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
