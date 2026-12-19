package model

import "time"

// 用户状态枚举
type UserState string

const (
	UserStateActive UserState = "ACTIVE" // 正常
	UserStateFrozen UserState = "FROZEN" // 风控，被冻结
	UserStateINIT   UserState = "INIT"   // 未实名认证
)

type User struct {
	ID                 uint64    `gorm:"primaryKey;autoIncrement" json:"id"`                                          // 用户ID（自增主键）
	NickName           string    `gorm:"column:nick_name;type:varchar(64)" json:"nickName"`                           // 用户昵称
	PasswordHash       string    `gorm:"column:password_hash;type:varchar(255)" json:"passwordHash"`                  // 加密后的密码
	Telephone          string    `gorm:"column:telephone;type:varchar(20)" json:"telephone"`                          // 手机号码
	State              UserState `gorm:"column:state;type:varchar(16);not null;default:ACTIVE" json:"state"`          // 用户状态（ACTIVE，FROZEN）
	InviteCode         string    `gorm:"column:invite_code;type:varchar(32)" json:"inviteCode"`                       // 邀请码
	InviterID          uint64    `gorm:"column:inviter_id;type:bigint unsigned" json:"inviterId"`                     // 邀请人用户ID
	ProfilePhotoURL    string    `gorm:"column:profile_photo_url;type:varchar(255)" json:"profilePhotoUrl"`           // 用户头像URL
	BlockChainURL      string    `gorm:"column:block_chain_url;type:varchar(255)" json:"blockChainUrl"`               // 区块链地址
	BlockChainPlatform string    `gorm:"column:block_chain_platform;type:varchar(32)" json:"blockChainPlatform"`      // 区块链平台
	RealName           string    `gorm:"column:real_name;type:varchar(255)" json:"realName"`                          // 真实姓名
	IDCardNo           string    `gorm:"column:id_card_no;type:varchar(32)" json:"idCardNo"`                          // 身份证no
	UserRole           string    `gorm:"column:user_role;type:varchar(16)" json:"userRole"`                           // 用户角色
	Deleted            uint64    `gorm:"column:deleted;type:bigint unsigned;not null;default:0" json:"deleted"`       // 是否逻辑删除，0为未删除，非0为已删除
	LockVersion        uint32    `gorm:"column:lock_version;type:int unsigned;not null;default:0" json:"lockVersion"` // 乐观锁版本号
	CreatedAt          time.Time `gorm:"column:created_at;type:datetime" json:"createdAt"`                            // 创建时间
	UpdatedAt          time.Time `gorm:"column:updated_at;type:datetime" json:"updatedAt"`                            // 最后更新时间
}
