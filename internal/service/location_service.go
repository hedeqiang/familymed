package service

import (
	"errors"
	"fmt"

	"github.com/hedeqiang/familymed/internal/model"
	"github.com/hedeqiang/familymed/internal/repository"
)

// LocationService 位置服务接口
type LocationService interface {
	// 位置CRUD
	CreateLocation(req *model.CreateLocationRequest, familyID uint) (*model.Location, error)
	UpdateLocation(id uint, req *model.UpdateLocationRequest, familyID uint) error
	DeleteLocation(id uint, familyID uint) error
	GetLocationByID(id uint, familyID uint) (*model.Location, error)

	// 位置列表
	GetLocationsByFamilyID(familyID uint) ([]model.Location, error)
	GetLocationsByParentID(familyID uint, parentID *uint) ([]model.Location, error)

	// 树形结构
	GetLocationTree(familyID uint) ([]model.LocationWithChildren, error)
}

// locationService 位置服务实现
type locationService struct {
	locationRepo repository.LocationRepository
}

// NewLocationService 创建位置服务
func NewLocationService() LocationService {
	return &locationService{
		locationRepo: repository.NewLocationRepository(),
	}
}

// CreateLocation 创建位置
func (s *locationService) CreateLocation(req *model.CreateLocationRequest, familyID uint) (*model.Location, error) {
	// 验证父位置是否存在(如果指定了父ID)
	if req.ParentID != nil {
		parent, err := s.locationRepo.FindByID(*req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("parent location not found: %w", err)
		}

		// 验证父位置属于同一家庭
		if parent.FamilyID != familyID {
			return nil, errors.New("parent location does not belong to this family")
		}
	}

	// 构建位置对象
	location := &model.Location{
		FamilyID:  familyID,
		ParentID:  req.ParentID,
		Name:      req.Name,
		Icon:      req.Icon,
		SortOrder: req.SortOrder,
	}

	// 保存到数据库(Repository会自动计算Level)
	if err := s.locationRepo.Create(location); err != nil {
		return nil, fmt.Errorf("failed to create location: %w", err)
	}

	return location, nil
}

// UpdateLocation 更新位置
func (s *locationService) UpdateLocation(id uint, req *model.UpdateLocationRequest, familyID uint) error {
	// 检查位置是否存在
	location, err := s.locationRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("location not found: %w", err)
	}

	// 验证权限
	if location.FamilyID != familyID {
		return errors.New("permission denied: location does not belong to this family")
	}

	// 更新字段
	if req.Name != nil {
		location.Name = *req.Name
	}
	if req.Icon != nil {
		location.Icon = *req.Icon
	}
	if req.SortOrder != nil {
		location.SortOrder = *req.SortOrder
	}

	// 保存更新
	if err := s.locationRepo.Update(location); err != nil {
		return fmt.Errorf("failed to update location: %w", err)
	}

	return nil
}

// DeleteLocation 删除位置
func (s *locationService) DeleteLocation(id uint, familyID uint) error {
	// 检查位置是否存在
	location, err := s.locationRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("location not found: %w", err)
	}

	// 验证权限
	if location.FamilyID != familyID {
		return errors.New("permission denied: location does not belong to this family")
	}

	// 检查是否有子位置
	children, err := s.locationRepo.FindByParentID(familyID, &id)
	if err != nil {
		return fmt.Errorf("failed to check children: %w", err)
	}
	if len(children) > 0 {
		return errors.New("cannot delete location with children, please delete children first")
	}

	// 删除位置
	if err := s.locationRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete location: %w", err)
	}

	return nil
}

// GetLocationByID 获取位置详情
func (s *locationService) GetLocationByID(id uint, familyID uint) (*model.Location, error) {
	location, err := s.locationRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("location not found: %w", err)
	}

	// 验证权限
	if location.FamilyID != familyID {
		return nil, errors.New("permission denied: location does not belong to this family")
	}

	return location, nil
}

// GetLocationsByFamilyID 获取家庭所有位置
func (s *locationService) GetLocationsByFamilyID(familyID uint) ([]model.Location, error) {
	return s.locationRepo.FindByFamilyID(familyID)
}

// GetLocationsByParentID 获取指定父位置的子位置
func (s *locationService) GetLocationsByParentID(familyID uint, parentID *uint) ([]model.Location, error) {
	return s.locationRepo.FindByParentID(familyID, parentID)
}

// GetLocationTree 获取位置树形结构
func (s *locationService) GetLocationTree(familyID uint) ([]model.LocationWithChildren, error) {
	// 获取所有位置
	allLocations, err := s.locationRepo.FindByFamilyID(familyID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch locations: %w", err)
	}

	// 构建树形结构
	return s.buildTree(allLocations, nil), nil
}

// buildTree 递归构建树形结构
func (s *locationService) buildTree(allLocations []model.Location, parentID *uint) []model.LocationWithChildren {
	var result []model.LocationWithChildren

	for _, loc := range allLocations {
		// 匹配父ID
		if (parentID == nil && loc.ParentID == nil) ||
			(parentID != nil && loc.ParentID != nil && *parentID == *loc.ParentID) {

			node := model.LocationWithChildren{
				Location: loc,
				Children: s.buildTree(allLocations, &loc.ID),
			}
			result = append(result, node)
		}
	}

	return result
}
