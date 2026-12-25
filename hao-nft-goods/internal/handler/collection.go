package handler

import (
	"strconv"

	"hao-nft-common/response"
	"hao-nft-goods/internal/model"
	"hao-nft-goods/internal/service"

	"github.com/gin-gonic/gin"
)

type CollectionListReq struct {
	State    model.CollectionState `form:"state" binding:"required,oneof=INIT SUCCEED REMOVED"`
	Keyword  string                `form:"keyword" binding:"required"`
	PageSize int                   `form:"pageSize" binding:"required"`
	PageNum  int                   `form:"pageNum" binding:"required"`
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

func HeldCollections(c *gin.Context) {
	var req CollectionListReq
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}
}
