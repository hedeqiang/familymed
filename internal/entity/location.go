package entity

import "time"

// Location 位置表
type Location struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	FamilyID  uint      `gorm:"column:family_id;not null;index" json:"family_id"`
	ParentID  *uint     `gorm:"column:parent_id;index" json:"parent_id,omitempty"`
	Name      string    `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Icon      string    `gorm:"column:icon;type:varchar(32)" json:"icon,omitempty"`
	Level     int8      `gorm:"column:level;type:tinyint;default:1" json:"level"`
	SortOrder int       `gorm:"column:sort_order;default:0" json:"sort_order"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Location) TableName() string {
	return "locations"
}
