package handler

import (
	"hao-nft-goods/internal/dto"
	"hao-nft-goods/internal/pkg/response"
	"hao-nft-goods/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CollectionList(c *gin.Context) {
	var req dto.CollectionListReq
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, response.CodeInvalidParam, err.Error())
		return
	}
	serviceResp, err := service.GetCollectionList(req)
	if err != nil {
		response.Error(c, response.CodeError, err.Error())
		return
	}
	response.Success(c, serviceResp)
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
	collction, err := service.GetGoodsInfo(id)
	if err != nil {
		response.Error(c, response.CodeInternalErr, err.Error())
		return
	}
	response.Success(c, collction)
}
