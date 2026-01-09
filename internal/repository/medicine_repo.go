package repository

import (
	"github.com/hedeqiang/familymed/internal/dto/request"
	"github.com/hedeqiang/familymed/internal/entity"
	"github.com/hedeqiang/familymed/pkg/database"
	"gorm.io/gorm"
)

// MedicineRepository 药品数据访问接口
type MedicineRepository interface {
	// 用户药品相关
	Create(medicine *entity.UserMedicine) error
	Update(medicine *entity.UserMedicine) error
	Delete(id uint) error
	FindByID(id uint) (*entity.UserMedicine, error)
	FindByFamilyID(familyID uint, page, pageSize int) ([]entity.UserMedicine, int64, error)
	FindByConditions(req *request.MedicineListRequest) ([]entity.UserMedicine, int64, error)
	FindExpiring(familyID uint, days int) ([]entity.UserMedicine, error)
	UpdateStatus(id uint, status int8) error

	// 药品基础库相关
	SearchMedicineByName(keyword string, limit int) ([]entity.Medicine, error)
	FindMedicineByBarcode(barcode string) (*entity.Medicine, error)
}

// medicineRepository 药品数据访问实现
type medicineRepository struct {
	db *gorm.DB
}

// NewMedicineRepository 创建药品Repository
func NewMedicineRepository() MedicineRepository {
	return &medicineRepository{
		db: database.DB,
	}
}

// Create 创建用户药品
func (r *medicineRepository) Create(medicine *entity.UserMedicine) error {
	return r.db.Create(medicine).Error
}

// Update 更新用户药品
func (r *medicineRepository) Update(medicine *entity.UserMedicine) error {
	return r.db.Save(medicine).Error
}

// Delete 删除用户药品(软删除,修改状态为0)
func (r *medicineRepository) Delete(id uint) error {
	return r.db.Model(&entity.UserMedicine{}).Where("id = ?", id).Update("status", 0).Error
}

// FindByID 根据ID查找用户药品
func (r *medicineRepository) FindByID(id uint) (*entity.UserMedicine, error) {
	var medicine entity.UserMedicine
	err := r.db.Where("id = ? AND status != 0", id).First(&medicine).Error
	if err != nil {
		return nil, err
	}
	return &medicine, nil
}

// FindByFamilyID 根据家庭ID查找药品列表(分页)
func (r *medicineRepository) FindByFamilyID(familyID uint, page, pageSize int) ([]entity.UserMedicine, int64, error) {
	var medicines []entity.UserMedicine
	var total int64

	query := r.db.Model(&entity.UserMedicine{}).Where("family_id = ? AND status != 0", familyID)

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&medicines).Error
	if err != nil {
		return nil, 0, err
	}

	return medicines, total, nil
}

// FindByConditions 根据条件查找药品列表
func (r *medicineRepository) FindByConditions(req *request.MedicineListRequest) ([]entity.UserMedicine, int64, error) {
	var medicines []entity.UserMedicine
	var total int64

	query := r.db.Model(&entity.UserMedicine{}).Where("family_id = ? AND status != 0", req.FamilyID)

	// 条件筛选
	if req.LocationID != nil {
		query = query.Where("location_id = ?", *req.LocationID)
	}
	if req.MemberID != nil {
		query = query.Where("member_id = ?", *req.MemberID)
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}
	if req.Keyword != "" {
		query = query.Where("name LIKE ?", "%"+req.Keyword+"%")
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	offset := (req.Page - 1) * req.PageSize

	// 查询
	err := query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&medicines).Error
	if err != nil {
		return nil, 0, err
	}

	return medicines, total, nil
}

// FindExpiring 查找即将过期的药品
func (r *medicineRepository) FindExpiring(familyID uint, days int) ([]entity.UserMedicine, error) {
	var medicines []entity.UserMedicine

	// 查询在指定天数内过期的药品
	err := r.db.Where("family_id = ? AND status IN (1,2) AND expire_date <= DATE_ADD(CURDATE(), INTERVAL ? DAY) AND expire_date >= CURDATE()",
		familyID, days).
		Order("expire_date ASC").
		Find(&medicines).Error

	if err != nil {
		return nil, err
	}
	return medicines, nil
}

// UpdateStatus 更新药品状态
func (r *medicineRepository) UpdateStatus(id uint, status int8) error {
	return r.db.Model(&entity.UserMedicine{}).Where("id = ?", id).Update("status", status).Error
}

// SearchMedicineByName 根据名称搜索药品基础库
func (r *medicineRepository) SearchMedicineByName(keyword string, limit int) ([]entity.Medicine, error) {
	var medicines []entity.Medicine
	err := r.db.Where("name LIKE ? AND status = 1", "%"+keyword+"%").
		Limit(limit).
		Find(&medicines).Error
	if err != nil {
		return nil, err
	}
	return medicines, nil
}

// FindMedicineByBarcode 根据条形码查找药品基础库
func (r *medicineRepository) FindMedicineByBarcode(barcode string) (*entity.Medicine, error) {
	var medicine entity.Medicine
	err := r.db.Where("barcode = ? AND status = 1", barcode).First(&medicine).Error
	if err != nil {
		return nil, err
	}
	return &medicine, nil
}
