package service

import (
	"hao-nft-goods/internal/dto"
	"hao-nft-goods/internal/infra/database"
	"hao-nft-goods/internal/model"
)

func GetCollectionList(req dto.CollectionListReq) (resp dto.CollectionListResp, err error) {
	var collections []model.Collection
	resp.PageSize = req.PageSize
	resp.PageNum = req.PageNum
	db := database.DB.Model(&model.Collection{}).Where("state = ?", req.State)
	if req.Keyword != "" {
		db = db.Where("name like ?", "%"+req.Keyword+"%")
	}
	err = db.Order("updated_at desc").
		Limit(req.PageSize).
		Offset((req.PageNum - 1) * req.PageSize).
		Find(&collections).Error
	if err != nil {
		return resp, err
	}
	resp.Total = int64(len(collections))
	collectionsVo := make([]dto.CollectionVo, len(collections))
	for i, v := range collections {
		collectionsVo[i] = dto.ConvertCollection(v)
	}
	resp.Collections = collectionsVo
	return resp, nil
}

func GetGoodsInfo(goods uint64) (vo dto.CollectionVo, err error) {
	var collection model.Collection
	collection.ID = uint64(goods)
	err = database.DB.First(&collection).Error
	if err != nil {
		return vo, err
	}
	vo = dto.ConvertCollection(collection)
	return
}
