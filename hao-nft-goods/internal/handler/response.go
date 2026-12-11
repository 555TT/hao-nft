package handler

import (
	"hao-nft-goods/internal/model"
	"time"

	"github.com/shopspring/decimal"
)

type CollectionListResp struct {
	Total       int            `json:"total"`
	PageSize    int            `json:"pageSize"`
	PageNum     int            `json:"pageNum"`
	Collections []CollectionVo `json:"collections"`
}

type CollectionVo struct {
	ID            uint64
	Name          string
	Cover         string
	Price         decimal.Decimal
	Quantity      uint64 // 总数量
	Text          string
	Inventory     uint64    // 库存
	SaleTime      time.Time // 藏品发售时间
	BookStartTime time.Time
	BookEndTime   time.Time
	CanBook       bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func ConvertCollection(collection model.Collection) CollectionVo {
	return CollectionVo{
		ID:            collection.ID,
		Name:          collection.Name,
		Cover:         collection.Cover,
		Price:         collection.Price,
		Quantity:      collection.Quantity,
		Text:          collection.Text,
		Inventory:     collection.SaleableInventory,
		SaleTime:      collection.SaleTime,
		BookStartTime: collection.BookStartTime,
		BookEndTime:   collection.BookEndTime,
		CanBook:       collection.CanBook,
		CreatedAt:     collection.CreatedAt,
		UpdatedAt:     collection.UpdatedAt,
	}
}
