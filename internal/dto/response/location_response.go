package response

import "github.com/hedeqiang/familymed/internal/entity"

// LocationWithChildren 带子位置的位置信息(用于树形结构)
type LocationWithChildren struct {
	entity.Location
	Children []LocationWithChildren `json:"children,omitempty"`
}
