package model

import "time"

// Family 家庭表
type Family struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Description string    `gorm:"column:description;type:varchar(255)" json:"description,omitempty"`
	InviteCode  string    `gorm:"column:invite_code;type:varchar(32);unique;index" json:"invite_code"`
	OwnerID     uint      `gorm:"column:owner_id;not null;index" json:"owner_id"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName 指定表名
func (Family) TableName() string {
	return "families"
}
