package request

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
