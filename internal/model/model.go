package model

import "time"

type Setting struct {
	Key         string  `gorm:"primaryKey;column:key" json:"key"`
	Value       string  `gorm:"column:value" json:"value"`
	Description *string `gorm:"column:description" json:"description,omitempty"`
}

func (Setting) TableName() string {
	return "settings"
}

type Domain struct {
	ID        uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string `gorm:"uniqueIndex;not null" json:"name"`
	IsEnabled bool   `gorm:"default:true" json:"isEnabled"`
}

func (Domain) TableName() string {
	return "domains"
}

type Subscription struct {
	ID        string    `gorm:"primaryKey;type:text" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	UUID      string    `gorm:"uniqueIndex;not null" json:"uuid"`
	IsEnabled bool      `gorm:"default:true" json:"isEnabled"`
	Inbounds  []Inbound `gorm:"foreignKey:SubscriptionID;constraint:OnDelete:CASCADE" json:"inbounds"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}

type Inbound struct {
	ID             uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	XuiID          int    `gorm:"column:xui_id" json:"xuiId"`
	Port           int    `gorm:"not null" json:"port"`
	Protocol       string `gorm:"not null" json:"protocol"`
	Remark         string `json:"remark,omitempty"`
	Link           string `json:"link,omitempty"`
	SubscriptionID string `gorm:"not null" json:"subscriptionId"`
}

func (Inbound) TableName() string {
	return "inbounds"
}

type Tunnel struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string `gorm:"not null" json:"name"`
	IP          string `gorm:"not null" json:"ip"`
	SSHPort     int    `gorm:"default:22" json:"sshPort"`
	Username    string `gorm:"not null" json:"username"`
	Password    string `gorm:"not null" json:"-"`
	Domain      string `json:"domain,omitempty"`
	IsInstalled bool   `gorm:"default:false" json:"isInstalled"`
}

func (Tunnel) TableName() string {
	return "tunnels"
}
