package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// HeldCollection 藏品持有记录。
type HeldCollection struct {
	ID             uint64          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`                    // 主键ID（自增主键）
	CollectionID   uint64          `gorm:"column:collection_id;type:bigint unsigned" json:"collectionId"`   // 藏品id
	Name           string          `gorm:"column:name;type:varchar(512)" json:"name"`                       // 藏品名称
	Cover          string          `gorm:"column:cover;type:varchar(512)" json:"cover"`                     // 藏品封面地址
	PurchasePrice  decimal.Decimal `gorm:"column:purchase_price;type:decimal(20,6)" json:"purchasePrice"`   // 购入价格
	ReferencePrice decimal.Decimal `gorm:"column:reference_price;type:decimal(20,6)" json:"referencePrice"` // 参考价格
	SerialNo       string          `gorm:"column:serial_no;type:varchar(256)" json:"serialNo"`              // 藏品编号
	NFTID          string          `gorm:"column:nft_id;type:varchar(256)" json:"nftId"`                    // NFT唯一编号
	PreID          uint64          `gorm:"column:pre_id;type:bigint unsigned" json:"preId"`                 // 上一个持有人id
	UserID         uint64          `gorm:"column:user_id;type:bigint unsigned" json:"userId"`               // 持有人id
	State          string          `gorm:"column:state;type:varchar(128)" json:"state"`                     // 状态
	TxHash         string          `gorm:"column:tx_hash;type:varchar(256)" json:"txHash"`                  // 交易hash
	Rarity         string          `gorm:"column:rarity;type:varchar(64)" json:"rarity"`                    // 稀有度
	SyncChainTime  time.Time       `gorm:"column:sync_chain_time;type:datetime" json:"syncChainTime"`       // 藏品同步时间
	DestroyTime    time.Time       `gorm:"column:destroy_time;type:datetime" json:"destroyTime"`            // 藏品销毁时间
	LockVersion    int32           `gorm:"column:lock_version;type:int" json:"lockVersion"`                 // 乐观锁版本号
	BizNo          string          `gorm:"column:biz_no;type:varchar(128)" json:"bizNo"`                    // 业务单据号
	BizType        string          `gorm:"column:biz_type;type:varchar(64)" json:"bizType"`                 // 业务类型
	CreatedAt      time.Time       `gorm:"column:created_at;autoCreateTime" json:"createdAt"`               // 创建时间
	UpdatedAt      time.Time       `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`               // 最后更新时间
	Deleted        uint64          `gorm:"column:deleted;type:bigint unsigned" json:"deleted"`              // 是否逻辑删除，0为未删除，非0为已删除
}

func (HeldCollection) TableName() string {
	return "held_collection"
}
