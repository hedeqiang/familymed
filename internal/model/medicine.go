package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// JSONArray JSON数组类型
type JSONArray []string

// Scan 实现sql.Scanner接口
func (j *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// Value 实现driver.Valuer接口
func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Medicine 药品基础库表
type Medicine struct {
	ID               uint      `gorm:"primarykey" json:"id"`
	Name             string    `gorm:"column:name;type:varchar(128);not null;index" json:"name"`
	CommonName       string    `gorm:"column:common_name;type:varchar(128)" json:"common_name,omitempty"`
	Pinyin           string    `gorm:"column:pinyin;type:varchar(128)" json:"pinyin,omitempty"`
	Manufacturer     string    `gorm:"column:manufacturer;type:varchar(128)" json:"manufacturer,omitempty"`
	ApprovalNumber   string    `gorm:"column:approval_number;type:varchar(64);index" json:"approval_number,omitempty"`
	Barcode          string    `gorm:"column:barcode;type:varchar(32);index" json:"barcode,omitempty"`
	Category         string    `gorm:"column:category;type:varchar(64)" json:"category,omitempty"`
	OTCType          *int8     `gorm:"column:otc_type;type:tinyint" json:"otc_type,omitempty"` // 1:甲类 2:乙类 0:处方药
	Spec             string    `gorm:"column:spec;type:varchar(64)" json:"spec,omitempty"`
	DosageForm       string    `gorm:"column:dosage_form;type:varchar(32)" json:"dosage_form,omitempty"`
	UsageDosage      string    `gorm:"column:usage_dosage;type:text" json:"usage_dosage,omitempty"`
	Indications      string    `gorm:"column:indications;type:text" json:"indications,omitempty"`
	Contraindications string   `gorm:"column:contraindications;type:text" json:"contraindications,omitempty"`
	Precautions      string    `gorm:"column:precautions;type:text" json:"precautions,omitempty"`
	SideEffects      string    `gorm:"column:side_effects;type:text" json:"side_effects,omitempty"`
	Interactions     string    `gorm:"column:interactions;type:text" json:"interactions,omitempty"`
	Storage          string    `gorm:"column:storage;type:varchar(128)" json:"storage,omitempty"`
	Images           JSONArray `gorm:"column:images;type:json" json:"images,omitempty"`
	Status           int8      `gorm:"column:status;type:tinyint;default:1" json:"status"` // 1:正常 0:下架
	CreatedAt        time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName 指定表名
func (Medicine) TableName() string {
	return "medicines"
}

// UserMedicine 用户药品表
type UserMedicine struct {
	ID             uint       `gorm:"primarykey" json:"id"`
	FamilyID       uint       `gorm:"column:family_id;not null;index" json:"family_id"`
	MedicineID     *uint      `gorm:"column:medicine_id;index" json:"medicine_id,omitempty"`
	MemberID       *uint      `gorm:"column:member_id;index" json:"member_id,omitempty"`
	LocationID     *uint      `gorm:"column:location_id;index" json:"location_id,omitempty"`
	Name           string     `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Manufacturer   string     `gorm:"column:manufacturer;type:varchar(128)" json:"manufacturer,omitempty"`
	Spec           string     `gorm:"column:spec;type:varchar(64)" json:"spec,omitempty"`
	BatchNumber    string     `gorm:"column:batch_number;type:varchar(64)" json:"batch_number,omitempty"`
	Barcode        string     `gorm:"column:barcode;type:varchar(32)" json:"barcode,omitempty"`
	ProductionDate *time.Time `gorm:"column:production_date;type:date" json:"production_date,omitempty"`
	ExpireDate     time.Time  `gorm:"column:expire_date;type:date;not null;index" json:"expire_date"`
	Quantity       int        `gorm:"column:quantity;default:1" json:"quantity"`
	Unit           string     `gorm:"column:unit;type:varchar(16);default:'盒'" json:"unit"`
	SafeStock      int        `gorm:"column:safe_stock;default:0" json:"safe_stock"`
	PurchaseDate   *time.Time `gorm:"column:purchase_date;type:date" json:"purchase_date,omitempty"`
	PurchasePrice  *float64   `gorm:"column:purchase_price;type:decimal(10,2)" json:"purchase_price,omitempty"`
	Images         JSONArray  `gorm:"column:images;type:json" json:"images,omitempty"`
	Notes          string     `gorm:"column:notes;type:text" json:"notes,omitempty"`
	Status         int8       `gorm:"column:status;type:tinyint;default:1;index" json:"status"` // 1:正常 2:即将过期 3:已过期 0:已删除
	CreatedAt      time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

// TableName 指定表名
func (UserMedicine) TableName() string {
	return "user_medicines"
}

// MedicineRecognizeRequest OCR识别请求
type MedicineRecognizeRequest struct {
	ImageURL string `json:"image_url" binding:"required"` // 图片URL
}

// MedicineRecognizeResponse OCR识别响应
type MedicineRecognizeResponse struct {
	Name           string     `json:"name"`            // 药品名称
	Manufacturer   string     `json:"manufacturer"`    // 生产厂家
	Spec           string     `json:"spec"`            // 规格
	ApprovalNumber string     `json:"approval_number"` // 批准文号
	ExpireDate     *time.Time `json:"expire_date"`     // 有效期
	Barcode        string     `json:"barcode"`         // 条形码
	Confidence     float64    `json:"confidence"`      // 识别置信度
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
	Category   string `form:"category"`   // 分类筛选
	LocationID *uint  `form:"location_id"` // 位置筛选
	MemberID   *uint  `form:"member_id"`   // 成员筛选
	Status     *int8  `form:"status"`      // 状态筛选: 1正常 2即将过期 3已过期
	Keyword    string `form:"keyword"`     // 关键词搜索
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}
