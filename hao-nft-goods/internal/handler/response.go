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
	ID            uint64          `json:"id"`
	Name          string          `json:"name"`
	Cover         string          `json:"cover"`
	Price         decimal.Decimal `json:"price"`
	Quantity      uint64          `json:"quantity"` // 总数量
	Text          string          `json:"text"`
	Inventory     uint64          `json:"inventory"` // 库存
	SaleTime      time.Time       `json:"saleTime"`  // 藏品发售时间
	BookStartTime time.Time       `json:"bookStartTime"`
	BookEndTime   time.Time       `json:"bookEndTime"`
	CanBook       int             `json:"canBook"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

func ConvertCollection(collection model.Collection) CollectionVo {
	return CollectionVo{
		ID:            collection.ID,
		Name:          collection.Name,
		Cover:         collection.Cover,
		Price:         collection.Price,
		Quantity:      collection.Quantity,
		Text:          collection.Detail,
		Inventory:     collection.SaleableInventory,
		SaleTime:      collection.SaleTime,
		BookStartTime: collection.BookStartTime,
		BookEndTime:   collection.BookEndTime,
		CanBook:       collection.CanBook,
		CreatedAt:     collection.CreatedAt,
		UpdatedAt:     collection.UpdatedAt,
	}
}
