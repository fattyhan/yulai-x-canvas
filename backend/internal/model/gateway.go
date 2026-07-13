package model

import "gorm.io/gorm"

type GatewayUser struct {
	ID        int            `gorm:"column:id" json:"id"`
	Username  string         `gorm:"column:username" json:"username"`
	Role      int            `gorm:"column:role" json:"role"`
	Status    int            `gorm:"column:status" json:"status"`
	Quota     int            `gorm:"column:quota" json:"quota"`
	UsedQuota int            `gorm:"column:used_quota" json:"usedQuota"`
	GroupID   *int           `gorm:"column:group_id" json:"groupId"`
	CreateBy  *int           `gorm:"column:create_by" json:"createBy"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at" json:"-"`
}

func (GatewayUser) TableName() string {
	return "users"
}

type GatewayUserGroup struct {
	ID          int    `gorm:"column:id"`
	Name        string `gorm:"column:name"`
	DisplayName string `gorm:"column:display_name"`
}

func (GatewayUserGroup) TableName() string {
	return "user_groups"
}

type GatewayChannelGroup struct {
	ID          int    `gorm:"column:id"`
	Name        string `gorm:"column:name"`
	DisplayName string `gorm:"column:display_name"`
	Enabled     bool   `gorm:"column:enabled"`
	CreateBy    *int   `gorm:"column:create_by"`
}

func (GatewayChannelGroup) TableName() string {
	return "channel_groups"
}

type GatewayToken struct {
	ID                 int            `gorm:"column:id" json:"id"`
	UserID             int            `gorm:"column:user_id" json:"userId"`
	Key                string         `gorm:"column:key" json:"-"`
	Status             int            `gorm:"column:status" json:"status"`
	Name               string         `gorm:"column:name" json:"name"`
	ExpiredTime        int64          `gorm:"column:expired_time" json:"expiredTime"`
	UnlimitedQuota     bool           `gorm:"column:unlimited_quota" json:"unlimitedQuota"`
	ModelLimitsEnabled bool           `gorm:"column:model_limits_enabled" json:"modelLimitsEnabled"`
	Group              string         `gorm:"column:group" json:"group"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at" json:"-"`
}

func (GatewayToken) TableName() string {
	return "tokens"
}

type GatewayAbility struct {
	Group     string `gorm:"column:group"`
	Model     string `gorm:"column:model"`
	ChannelID int    `gorm:"column:channel_id"`
	Enabled   bool   `gorm:"column:enabled"`
}

func (GatewayAbility) TableName() string {
	return "abilities"
}

type GatewayChannel struct {
	ID       int    `gorm:"column:id"`
	Type     int    `gorm:"column:type"`
	Status   int    `gorm:"column:status"`
	CreateBy *int   `gorm:"column:create_by"`
	Models   string `gorm:"column:models"`
}

func (GatewayChannel) TableName() string {
	return "channels"
}

// GatewayModelMeta 对应网关 models 表（Model 结构体，GORM 默认表名 models），
// 保存模型自定义端点覆盖配置。
type GatewayModelMeta struct {
	ModelName string         `gorm:"column:model_name"`
	Endpoints string         `gorm:"column:endpoints"`
	Status    int            `gorm:"column:status"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (GatewayModelMeta) TableName() string {
	return "models"
}
