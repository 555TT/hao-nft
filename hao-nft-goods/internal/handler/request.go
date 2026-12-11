package handler

import "hao-nft-goods/internal/model"

type CollectionListReq struct {
	State    model.CollectionState `form:"state" binding:"required,oneof=INIT SUCCEED REMOVED"`
	Keyword  string                `form:"keyword" binding:"required"`
	PageSize int                   `form:"pageSize" binding:"required"`
	PageNum  int                   `form:"pageNum" binding:"required"`
}

type CollectionInfoReq struct {
}
