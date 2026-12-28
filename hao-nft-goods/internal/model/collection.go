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
	State             CollectionState `gorm:"column:state;type:varchar(32)" json:"state"`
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

type HeldCollectionState string

const (
	HeldCollectionStateINIT       HeldCollectionState = "INIT"       // 创建或转入持有记录，等待后续处理
	HeldCollectionStateACTIVED    HeldCollectionState = "ACTIVETE"   // 激活后写入 nftId、txHash、链同步时间
	HeldCollectionStateINACTIVED  HeldCollectionState = "INACTIVED"  // 藏品转让后，原持有人的记录失效
	HeldCollectionStateDESTROYING HeldCollectionState = "DESTROYING" // 已发起销毁
	HeldCollectionStateDESTROYED  HeldCollectionState = "DESTROYED"  // 销毁完成

)

// HeldCollection 藏品持有记录。
type HeldCollection struct {
	ID             uint64              `gorm:"column:id;primaryKey;autoIncrement" json:"id"`                    // 主键ID（自增主键）
	CollectionID   uint64              `gorm:"column:collection_id;type:bigint unsigned" json:"collectionId"`   // 藏品id
	Name           string              `gorm:"column:name;type:varchar(512)" json:"name"`                       // 藏品名称
	Cover          string              `gorm:"column:cover;type:varchar(512)" json:"cover"`                     // 藏品封面地址
	PurchasePrice  decimal.Decimal     `gorm:"column:purchase_price;type:decimal(20,6)" json:"purchasePrice"`   // 购入价格
	ReferencePrice decimal.Decimal     `gorm:"column:reference_price;type:decimal(20,6)" json:"referencePrice"` // 参考价格
	SerialNo       string              `gorm:"column:serial_no;type:varchar(256)" json:"serialNo"`              // 藏品编号
	NFTID          string              `gorm:"column:nft_id;type:varchar(256)" json:"nftId"`                    // NFT唯一编号
	PreID          uint64              `gorm:"column:pre_id;type:bigint unsigned" json:"preId"`                 // 上一个持有人id
	UserID         uint64              `gorm:"column:user_id;type:bigint unsigned" json:"userId"`               // 持有人id
	State          HeldCollectionState `gorm:"column:state;type:varchar(32)" json:"state"`                      // 状态
	TxHash         string              `gorm:"column:tx_hash;type:varchar(256)" json:"txHash"`                  // 交易hash
	Rarity         string              `gorm:"column:rarity;type:varchar(64)" json:"rarity"`                    // 稀有度
	SyncChainTime  time.Time           `gorm:"column:sync_chain_time;type:datetime" json:"syncChainTime"`       // 藏品同步时间
	DestroyTime    time.Time           `gorm:"column:destroy_time;type:datetime" json:"destroyTime"`            // 藏品销毁时间
	LockVersion    int32               `gorm:"column:lock_version;type:int" json:"lockVersion"`                 // 乐观锁版本号
	BizNo          string              `gorm:"column:biz_no;type:varchar(128)" json:"bizNo"`                    // 业务单据号
	BizType        string              `gorm:"column:biz_type;type:varchar(64)" json:"bizType"`                 // 业务类型
	CreatedAt      time.Time           `gorm:"column:created_at;autoCreateTime" json:"createdAt"`               // 创建时间
	UpdatedAt      time.Time           `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`               // 最后更新时间
	Deleted        uint64              `gorm:"column:deleted;type:bigint unsigned" json:"deleted"`              // 是否逻辑删除，0为未删除，非0为已删除
}

func (HeldCollection) TableName() string {
	return "held_collection"
}
