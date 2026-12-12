package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type CollectionState string

// 藏品状态枚举
const (
	CollectionStateInit    CollectionState = "INIT"
	CollectionStateSucceed CollectionState = "SUCCEED"
	CollectionStateRemoved CollectionState = "REMOVED"
)

// Collection 藏品model
type Collection struct {
	ID                uint64          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name              string          `gorm:"column:name;type:varchar(512)" json:"name"`
	Cover             string          `gorm:"column:cover;type:varchar(512)" json:"cover"`
	ClassID           string          `gorm:"column:class_id;type:varchar(128)" json:"classId"`
	Price             decimal.Decimal `gorm:"column:price;type:decimal(20,3)" json:"price"`
	Quantity          uint64          `gorm:"column:quantity;type:bigint unsigned" json:"quantity"`
	Detail            string          `gorm:"column:detail;type:text" json:"detail"`
	SaleableInventory uint64          `gorm:"column:saleable_inventory;type:bigint unsigned" json:"saleableInventory"`
	Identifier        string          `gorm:"column:identifier;type:varchar(128)" json:"identifier"`
	OccupiedInventory uint64          `gorm:"column:occupied_inventory;type:bigint unsigned" json:"occupiedInventory"`
	State             CollectionState `gorm:"column:state;type:varchar(128)" json:"state"`
	SaleTime          time.Time       `gorm:"column:sale_time;type:datetime" json:"saleTime"`            // 藏品发售时间
	SyncChainTime     time.Time       `gorm:"column:sync_chain_time;type:datetime" json:"syncChainTime"` // 藏品上链时间
	BookStartTime     time.Time       `gorm:"column:book_start_time;type:datetime" json:"bookStartTime"` // 预约开始时间
	BookEndTime       time.Time       `gorm:"column:book_end_time;type:datetime" json:"bookEndTime"`     // 预约结束时间
	CanBook           int             `gorm:"column:can_book;type:int" json:"canBook"`                   // 是否可预约
	LockVersion       uint32          `gorm:"column:lock_version;type:int" json:"lockVersion"`
	CreatorID         string          `gorm:"column:creator_id;type:varchar(128)" json:"creatorId"`
	Version           uint32          `gorm:"column:version;type:int" json:"version"` // 修改版本
	CreatedAt         time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt         time.Time       `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	Deleted           uint64          `gorm:"column:deleted" json:"deleted"`
}

func (Collection) TableName() string {
	return "collection"
}
