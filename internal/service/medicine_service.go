package service

import (
	"errors"
	"fmt"
	"github.com/hedeqiang/familymed/internal/dto/request"
	"github.com/hedeqiang/familymed/internal/dto/response"
	"time"

	"github.com/hedeqiang/familymed/internal/entity"
	"github.com/hedeqiang/familymed/internal/repository"
)

// MedicineService 药品服务接口
type MedicineService interface {
	// OCR识别
	RecognizeMedicine(imageURL string) (*response.MedicineRecognizeResponse, error)

	// 药品基础库查询
	SearchMedicineByName(keyword string, limit int) ([]entity.Medicine, error)
	FindMedicineByBarcode(barcode string) (*entity.Medicine, error)

	// 用户药品CRUD
	AddMedicine(req *request.AddMedicineRequest, familyID uint) (*entity.UserMedicine, error)
	UpdateMedicine(id uint, req *request.UpdateMedicineRequest, familyID uint) error
	DeleteMedicine(id uint, familyID uint) error
	GetMedicineByID(id uint, familyID uint) (*entity.UserMedicine, error)
	GetMedicineList(req *request.MedicineListRequest) ([]entity.UserMedicine, int64, error)

	// 过期管理
	GetExpiringMedicines(familyID uint, days int) ([]entity.UserMedicine, error)
	UpdateMedicineStatus(id uint, status int8) error
	CheckAndUpdateExpiredMedicines(familyID uint) error
}

// medicineService 药品服务实现
type medicineService struct {
	medicineRepo repository.MedicineRepository
	ocrService   OCRService
}

// NewMedicineService 创建药品服务
func NewMedicineService() MedicineService {
	return &medicineService{
		medicineRepo: repository.NewMedicineRepository(),
		ocrService:   NewOCRService(),
	}
}

// RecognizeMedicine OCR识别药品
func (s *medicineService) RecognizeMedicine(imageURL string) (*response.MedicineRecognizeResponse, error) {
	if imageURL == "" {
		return nil, errors.New("image URL is required")
	}

	// 调用OCR服务识别
	result, err := s.ocrService.RecognizeMedicine(imageURL)
	if err != nil {
		return nil, fmt.Errorf("OCR recognition failed: %w", err)
	}

	// 如果识别到条形码,尝试从药品库匹配
	if result.Barcode != "" {
		medicine, err := s.medicineRepo.FindMedicineByBarcode(result.Barcode)
		if err == nil && medicine != nil {
			// 补充基础库信息
			if result.Name == "" {
				result.Name = medicine.Name
			}
			if result.Manufacturer == "" {
				result.Manufacturer = medicine.Manufacturer
			}
			if result.Spec == "" {
				result.Spec = medicine.Spec
			}
		}
	}

	return result, nil
}

// SearchMedicineByName 根据名称搜索药品基础库
func (s *medicineService) SearchMedicineByName(keyword string, limit int) ([]entity.Medicine, error) {
	if keyword == "" {
		return []entity.Medicine{}, nil
	}

	if limit <= 0 {
		limit = 10
	}

	return s.medicineRepo.SearchMedicineByName(keyword, limit)
}

// FindMedicineByBarcode 根据条形码查找药品基础库
func (s *medicineService) FindMedicineByBarcode(barcode string) (*entity.Medicine, error) {
	if barcode == "" {
		return nil, errors.New("barcode is required")
	}

	return s.medicineRepo.FindMedicineByBarcode(barcode)
}

// AddMedicine 添加用户药品
func (s *medicineService) AddMedicine(req *request.AddMedicineRequest, familyID uint) (*entity.UserMedicine, error) {
	// 构建用户药品记录
	medicine := &entity.UserMedicine{
		FamilyID:       familyID,
		Name:           req.Name,
		Manufacturer:   req.Manufacturer,
		Spec:           req.Spec,
		BatchNumber:    req.BatchNumber,
		Barcode:        req.Barcode,
		ProductionDate: req.ProductionDate,
		ExpireDate:     req.ExpireDate,
		Quantity:       req.Quantity,
		Unit:           req.Unit,
		SafeStock:      req.SafeStock,
		LocationID:     req.LocationID,
		MemberID:       req.MemberID,
		PurchaseDate:   req.PurchaseDate,
		PurchasePrice:  req.PurchasePrice,
		Images:         req.Images,
		Notes:          req.Notes,
		Status:         1, // 默认正常状态
	}

	// 设置默认值
	if medicine.Quantity == 0 {
		medicine.Quantity = 1
	}
	if medicine.Unit == "" {
		medicine.Unit = "盒"
	}

	// 计算状态(是否即将过期或已过期)
	medicine.Status = s.calculateMedicineStatus(medicine.ExpireDate)

	// 保存到数据库
	if err := s.medicineRepo.Create(medicine); err != nil {
		return nil, fmt.Errorf("failed to create medicine: %w", err)
	}

	return medicine, nil
}

// UpdateMedicine 更新用户药品
func (s *medicineService) UpdateMedicine(id uint, req *request.UpdateMedicineRequest, familyID uint) error {
	// 检查药品是否存在且属于该家庭
	medicine, err := s.medicineRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("medicine not found: %w", err)
	}

	if medicine.FamilyID != familyID {
		return errors.New("permission denied: medicine does not belong to this family")
	}

	// 更新字段
	if req.Quantity != nil {
		medicine.Quantity = *req.Quantity
	}
	if req.SafeStock != nil {
		medicine.SafeStock = *req.SafeStock
	}
	if req.LocationID != nil {
		medicine.LocationID = req.LocationID
	}
	if req.Notes != nil {
		medicine.Notes = *req.Notes
	}
	if req.Images != nil {
		medicine.Images = req.Images
	}
	if req.ExpireDate != nil {
		medicine.ExpireDate = *req.ExpireDate
		// 重新计算状态
		medicine.Status = s.calculateMedicineStatus(medicine.ExpireDate)
	}

	// 保存更新
	if err := s.medicineRepo.Update(medicine); err != nil {
		return fmt.Errorf("failed to update medicine: %w", err)
	}

	return nil
}

// DeleteMedicine 删除用户药品(软删除)
func (s *medicineService) DeleteMedicine(id uint, familyID uint) error {
	// 检查药品是否存在且属于该家庭
	medicine, err := s.medicineRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("medicine not found: %w", err)
	}

	if medicine.FamilyID != familyID {
		return errors.New("permission denied: medicine does not belong to this family")
	}

	// 软删除(修改状态为0)
	if err := s.medicineRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete medicine: %w", err)
	}

	return nil
}

// GetMedicineByID 获取药品详情
func (s *medicineService) GetMedicineByID(id uint, familyID uint) (*entity.UserMedicine, error) {
	medicine, err := s.medicineRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("medicine not found: %w", err)
	}

	// 验证权限
	if medicine.FamilyID != familyID {
		return nil, errors.New("permission denied: medicine does not belong to this family")
	}

	return medicine, nil
}

// GetMedicineList 获取药品列表
func (s *medicineService) GetMedicineList(req *request.MedicineListRequest) ([]entity.UserMedicine, int64, error) {
	return s.medicineRepo.FindByConditions(req)
}

// GetExpiringMedicines 获取即将过期的药品
func (s *medicineService) GetExpiringMedicines(familyID uint, days int) ([]entity.UserMedicine, error) {
	if days <= 0 {
		days = 30 // 默认30天
	}

	return s.medicineRepo.FindExpiring(familyID, days)
}

// UpdateMedicineStatus 更新药品状态
func (s *medicineService) UpdateMedicineStatus(id uint, status int8) error {
	return s.medicineRepo.UpdateStatus(id, status)
}

// CheckAndUpdateExpiredMedicines 检查并更新过期药品状态
func (s *medicineService) CheckAndUpdateExpiredMedicines(familyID uint) error {
	// 获取该家庭所有药品
	req := &request.MedicineListRequest{
		FamilyID: familyID,
		Page:     1,
		PageSize: 1000, // 足够大的值获取所有药品
	}

	medicines, _, err := s.medicineRepo.FindByConditions(req)
	if err != nil {
		return fmt.Errorf("failed to fetch medicines: %w", err)
	}

	// 检查每个药品的过期状态
	for _, medicine := range medicines {
		newStatus := s.calculateMedicineStatus(medicine.ExpireDate)
		if newStatus != medicine.Status {
			if err := s.medicineRepo.UpdateStatus(medicine.ID, newStatus); err != nil {
				// 记录错误但继续处理其他药品
				fmt.Printf("failed to update medicine %d status: %v\n", medicine.ID, err)
			}
		}
	}

	return nil
}

// calculateMedicineStatus 计算药品状态
// 1: 正常, 2: 即将过期(30天内), 3: 已过期
func (s *medicineService) calculateMedicineStatus(expireDate time.Time) int8 {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	// 已过期
	if expireDate.Before(today) {
		return 3
	}

	// 即将过期(30天内)
	thirtyDaysLater := today.AddDate(0, 0, 30)
	if expireDate.Before(thirtyDaysLater) {
		return 2
	}

	// 正常
	return 1
}
