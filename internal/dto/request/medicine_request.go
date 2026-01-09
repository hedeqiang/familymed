package request

import "time"

// MedicineRecognizeRequest OCR识别请求
type MedicineRecognizeRequest struct {
	ImageURL string `json:"image_url" binding:"required"`
}

// AddMedicineRequest 添加药品请求
type AddMedicineRequest struct {
	Name           string     `json:"name" binding:"required"`
	Manufacturer   string     `json:"manufacturer"`
	Spec           string     `json:"spec"`
	BatchNumber    string     `json:"batch_number"`
	Barcode        string     `json:"barcode"`
	ProductionDate *time.Time `json:"production_date"`
	ExpireDate     time.Time  `json:"expire_date" binding:"required"`
	Quantity       int        `json:"quantity"`
	Unit           string     `json:"unit"`
	SafeStock      int        `json:"safe_stock"`
	LocationID     *uint      `json:"location_id"`
	MemberID       *uint      `json:"member_id"`
	PurchaseDate   *time.Time `json:"purchase_date"`
	PurchasePrice  *float64   `json:"purchase_price"`
	Images         []string   `json:"images"`
	Notes          string     `json:"notes"`
}

// UpdateMedicineRequest 更新药品请求
type UpdateMedicineRequest struct {
	Quantity   *int       `json:"quantity"`
	SafeStock  *int       `json:"safe_stock"`
	LocationID *uint      `json:"location_id"`
	Notes      *string    `json:"notes"`
	Images     []string   `json:"images"`
	ExpireDate *time.Time `json:"expire_date"`
}

// MedicineListRequest 药品列表查询请求
type MedicineListRequest struct {
	FamilyID   uint   `form:"family_id" binding:"required"`
	Category   string `form:"category"`
	LocationID *uint  `form:"location_id"`
	MemberID   *uint  `form:"member_id"`
	Status     *int8  `form:"status"`
	Keyword    string `form:"keyword"`
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}
