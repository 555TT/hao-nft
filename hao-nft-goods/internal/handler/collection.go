package handler

import (
	"strconv"
	"time"

	"hao-nft-common/response"
	"hao-nft-goods/internal/model"
	"hao-nft-goods/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type CollectionListReq struct {
	State    model.CollectionState `form:"state" binding:"required,oneof=INIT SUCCEED REMOVED"`
	Keyword  string                `form:"keyword" binding:"required"`
	PageSize int                   `form:"pageSize" binding:"required"`
	PageNum  int                   `form:"pageNum" binding:"required"`
}

type CollectionListResp struct {
	Total       int            `json:"total"`
	PageSize    int            `json:"pageSize"`
	PageNum     int            `json:"pageNum"`
	Collections []CollectionVo `json:"collections"`
}

func CollectionList(c *gin.Context) {
	var req CollectionListReq
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}
	collections, err := service.GetCollectionList(req.State, req.Keyword, req.PageNum, req.PageSize)
	if err != nil {
		response.Error(c, response.CodeError, err.Error())
		return
	}
	// model to vo
	collectionVos := make([]CollectionVo, len(collections))
	for i, v := range collections {
		collectionVos[i] = ConvertCollection(v)
	}

	response.Success(c, CollectionListResp{
		Total:       len(collectionVos),
		PageSize:    req.PageSize,
		PageNum:     req.PageNum,
		Collections: collectionVos,
	})
}

func CollectionInfo(c *gin.Context) {
	goodsId := c.Query("goodsId")
	if goodsId == "" {
		response.Error(c, response.CodeInvalidParam, "goodsId is required")
		return
	}
	id, err := strconv.ParseUint(goodsId, 10, 64)
	if err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}
	collection, err := service.GetGoodsInfo(id)
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	response.Success(c, ConvertCollection(collection))
}

type HeldCollectionListReq struct {
	Keyword  string                    `form:"keyword" binding:"required"`
	State    model.HeldCollectionState `form:"state" binding:"required,oneof=INIT ACTIVED INACTIVED DESTROYING DESTROYED"`
	PageSize int                       `form:"pageSize" binding:"required"`
	PageNum  int                       `form:"pageNum" binding:"required"`
}

type HeldCollectionListResp struct {
	Total           int                `json:"total"`
	PageSize        int                `json:"pageSize"`
	PageNum         int                `json:"pageNum"`
	HeldCollections []HeldCollectionVo `json:"heldCollections"`
}

// HeldCollections 是 用户持有藏品 接口的handler
func HeldCollections(c *gin.Context) {
	var req HeldCollectionListReq
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}
	heldCollections, err := service.GetUserHeldCollections(c, req.Keyword, req.State, req.PageNum, req.PageSize)
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	// model to vo
	heldCollectionVos := make([]HeldCollectionVo, len(heldCollections))
	for i, heldCollection := range heldCollections {
		heldCollectionVos[i] = ConvertHeldCollection(heldCollection)
	}
	response.Success(c, HeldCollectionListResp{
		Total:           len(heldCollectionVos),
		PageSize:        req.PageSize,
		PageNum:         req.PageNum,
		HeldCollections: heldCollectionVos,
	})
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

type HeldCollectionVo struct {
	ID             uint64                    `json:"id"`
	CollectionID   uint64                    `json:"collectionId"`
	Name           string                    `json:"name"`
	Cover          string                    `json:"cover"`
	PurchasePrice  decimal.Decimal           `json:"purchasePrice"`
	ReferencePrice decimal.Decimal           `json:"referencePrice"`
	SerialNo       string                    `json:"serialNo"`
	NFTID          string                    `json:"nftId"`
	PreID          uint64                    `json:"preId"`
	UserID         uint64                    `json:"userId"`
	State          model.HeldCollectionState `json:"state"`
	TxHash         string                    `json:"txHash"`
	Rarity         string                    `json:"rarity"`
	SyncChainTime  time.Time                 `json:"syncChainTime"`
	DestroyTime    time.Time                 `json:"destroyTime"`
	LockVersion    int32                     `json:"lockVersion"`
	BizNo          string                    `json:"bizNo"`
	BizType        string                    `json:"bizType"`
	CreatedAt      time.Time                 `json:"createdAt"`
	UpdatedAt      time.Time                 `json:"updatedAt"`
}

func ConvertHeldCollection(heldCollection model.HeldCollection) HeldCollectionVo {
	return HeldCollectionVo{
		ID:             heldCollection.ID,
		CollectionID:   heldCollection.CollectionID,
		Name:           heldCollection.Name,
		Cover:          heldCollection.Cover,
		PurchasePrice:  heldCollection.PurchasePrice,
		ReferencePrice: heldCollection.ReferencePrice,
		SerialNo:       heldCollection.SerialNo,
		NFTID:          heldCollection.NFTID,
		PreID:          heldCollection.PreID,
		UserID:         heldCollection.UserID,
		State:          heldCollection.State,
		TxHash:         heldCollection.TxHash,
		Rarity:         heldCollection.Rarity,
		SyncChainTime:  heldCollection.SyncChainTime,
		DestroyTime:    heldCollection.DestroyTime,
		LockVersion:    heldCollection.LockVersion,
		BizNo:          heldCollection.BizNo,
		BizType:        heldCollection.BizType,
		CreatedAt:      heldCollection.CreatedAt,
		UpdatedAt:      heldCollection.UpdatedAt,
	}
}
