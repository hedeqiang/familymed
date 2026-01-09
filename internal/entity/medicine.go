package entity

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// JSONArray JSON数组类型
type JSONArray []string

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

func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Medicine 药品基础库表
type Medicine struct {
	ID                uint      `gorm:"primarykey" json:"id"`
	Name              string    `gorm:"column:name;type:varchar(128);not null;index" json:"name"`
	CommonName        string    `gorm:"column:common_name;type:varchar(128)" json:"common_name,omitempty"`
	Pinyin            string    `gorm:"column:pinyin;type:varchar(128)" json:"pinyin,omitempty"`
	Manufacturer      string    `gorm:"column:manufacturer;type:varchar(128)" json:"manufacturer,omitempty"`
	ApprovalNumber    string    `gorm:"column:approval_number;type:varchar(64);index" json:"approval_number,omitempty"`
	Barcode           string    `gorm:"column:barcode;type:varchar(32);index" json:"barcode,omitempty"`
	Category          string    `gorm:"column:category;type:varchar(64)" json:"category,omitempty"`
	OTCType           *int8     `gorm:"column:otc_type;type:tinyint" json:"otc_type,omitempty"` // 1:甲类 2:乙类 0:处方药
	Spec              string    `gorm:"column:spec;type:varchar(64)" json:"spec,omitempty"`
	DosageForm        string    `gorm:"column:dosage_form;type:varchar(32)" json:"dosage_form,omitempty"`
	UsageDosage       string    `gorm:"column:usage_dosage;type:text" json:"usage_dosage,omitempty"`
	Indications       string    `gorm:"column:indications;type:text" json:"indications,omitempty"`
	Contraindications string    `gorm:"column:contraindications;type:text" json:"contraindications,omitempty"`
	Precautions       string    `gorm:"column:precautions;type:text" json:"precautions,omitempty"`
	SideEffects       string    `gorm:"column:side_effects;type:text" json:"side_effects,omitempty"`
	Interactions      string    `gorm:"column:interactions;type:text" json:"interactions,omitempty"`
	Storage           string    `gorm:"column:storage;type:varchar(128)" json:"storage,omitempty"`
	Images            JSONArray `gorm:"column:images;type:json" json:"images,omitempty"`
	Status            int8      `gorm:"column:status;type:tinyint;default:1" json:"status"` // 1:正常 0:下架
	CreatedAt         time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at" json:"updated_at"`
}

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

func (UserMedicine) TableName() string {
	return "user_medicines"
}
