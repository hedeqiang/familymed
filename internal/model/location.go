package model

import "time"

// Location 位置表
type Location struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	FamilyID  uint      `gorm:"column:family_id;not null;index" json:"family_id"`
	ParentID  *uint     `gorm:"column:parent_id;index" json:"parent_id,omitempty"`
	Name      string    `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Icon      string    `gorm:"column:icon;type:varchar(32)" json:"icon,omitempty"`
	Level     int8      `gorm:"column:level;type:tinyint;default:1" json:"level"` // 层级
	SortOrder int       `gorm:"column:sort_order;default:0" json:"sort_order"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

// TableName 指定表名
func (Location) TableName() string {
	return "locations"
}

// LocationWithChildren 带子位置的位置信息(用于树形结构)
type LocationWithChildren struct {
	Location
	Children []LocationWithChildren `json:"children,omitempty"`
}

// CreateLocationRequest 创建位置请求
type CreateLocationRequest struct {
	Name      string `json:"name" binding:"required"`
	ParentID  *uint  `json:"parent_id"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
}

// UpdateLocationRequest 更新位置请求
type UpdateLocationRequest struct {
	Name      *string `json:"name"`
	Icon      *string `json:"icon"`
	SortOrder *int    `json:"sort_order"`
}
