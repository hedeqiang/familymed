package repository

import (
	"github.com/hedeqiang/familymed/internal/model"
	"github.com/hedeqiang/familymed/pkg/database"
	"gorm.io/gorm"
)

// LocationRepository 位置数据访问接口
type LocationRepository interface {
	Create(location *model.Location) error
	Update(location *model.Location) error
	Delete(id uint) error
	FindByID(id uint) (*model.Location, error)
	FindByFamilyID(familyID uint) ([]model.Location, error)
	FindByParentID(familyID uint, parentID *uint) ([]model.Location, error)
}

// locationRepository 位置数据访问实现
type locationRepository struct {
	db *gorm.DB
}

// NewLocationRepository 创建位置Repository
func NewLocationRepository() LocationRepository {
	return &locationRepository{
		db: database.DB,
	}
}

// Create 创建位置
func (r *locationRepository) Create(location *model.Location) error {
	// 计算层级
	if location.ParentID != nil {
		var parent model.Location
		if err := r.db.First(&parent, *location.ParentID).Error; err == nil {
			location.Level = parent.Level + 1
		}
	} else {
		location.Level = 1
	}

	return r.db.Create(location).Error
}

// Update 更新位置
func (r *locationRepository) Update(location *model.Location) error {
	return r.db.Save(location).Error
}

// Delete 删除位置
func (r *locationRepository) Delete(id uint) error {
	return r.db.Delete(&model.Location{}, id).Error
}

// FindByID 根据ID查找位置
func (r *locationRepository) FindByID(id uint) (*model.Location, error) {
	var location model.Location
	err := r.db.First(&location, id).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// FindByFamilyID 根据家庭ID查找所有位置
func (r *locationRepository) FindByFamilyID(familyID uint) ([]model.Location, error) {
	var locations []model.Location
	err := r.db.Where("family_id = ?", familyID).Order("sort_order ASC, created_at ASC").Find(&locations).Error
	if err != nil {
		return nil, err
	}
	return locations, nil
}

// FindByParentID 根据父ID查找子位置
func (r *locationRepository) FindByParentID(familyID uint, parentID *uint) ([]model.Location, error) {
	var locations []model.Location
	query := r.db.Where("family_id = ?", familyID)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	err := query.Order("sort_order ASC, created_at ASC").Find(&locations).Error
	if err != nil {
		return nil, err
	}
	return locations, nil
}
