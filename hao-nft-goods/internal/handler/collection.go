package handler

import (
	"hao-nft-goods/internal/service"
	"hao-nft-goods/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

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
