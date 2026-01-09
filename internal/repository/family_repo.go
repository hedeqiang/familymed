package repository

import (
	"github.com/hedeqiang/familymed/internal/entity"
	"github.com/hedeqiang/familymed/pkg/database"
	"gorm.io/gorm"
)

// FamilyRepository 家庭数据访问接口
type FamilyRepository interface {
	FindAll() ([]entity.Family, error)
	FindByID(id uint) (*entity.Family, error)
}

// familyRepository 家庭数据访问实现
type familyRepository struct {
	db *gorm.DB
}

// NewFamilyRepository 创建家庭Repository
func NewFamilyRepository() FamilyRepository {
	return &familyRepository{
		db: database.DB,
	}
}

// FindAll 查找所有家庭
func (r *familyRepository) FindAll() ([]entity.Family, error) {
	var families []entity.Family
	err := r.db.Find(&families).Error
	if err != nil {
		return nil, err
	}
	return families, nil
}

// FindByID 根据ID查找家庭
func (r *familyRepository) FindByID(id uint) (*entity.Family, error) {
	var family entity.Family
	err := r.db.First(&family, id).Error
	if err != nil {
		return nil, err
	}
	return &family, nil
}
