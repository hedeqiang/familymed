package scheduler

import (
	"log"

	"github.com/hedeqiang/familymed/internal/repository"
	"github.com/hedeqiang/familymed/internal/service"
)

// MedicineExpiryJob 药品过期检查任务
type MedicineExpiryJob struct {
	medicineService service.MedicineService
	familyRepo      repository.FamilyRepository
}

// NewMedicineExpiryJob 创建药品过期检查任务
func NewMedicineExpiryJob() *MedicineExpiryJob {
	return &MedicineExpiryJob{
		medicineService: service.NewMedicineService(),
		familyRepo:      repository.NewFamilyRepository(),
	}
}

// Run 执行过期检查任务
func (j *MedicineExpiryJob) Run() {
	log.Println("[MedicineExpiryJob] Starting medicine expiry check...")

	// 获取所有家庭
	families, err := j.familyRepo.FindAll()
	if err != nil {
		log.Printf("[MedicineExpiryJob] Failed to fetch families: %v", err)
		return
	}

	if len(families) == 0 {
		log.Println("[MedicineExpiryJob] No families found")
		return
	}

	log.Printf("[MedicineExpiryJob] Checking %d families", len(families))

	// 遍历每个家庭,检查过期药品
	totalChecked := 0
	totalUpdated := 0

	for _, family := range families {
		// 检查并更新该家庭的过期药品状态
		err := j.medicineService.CheckAndUpdateExpiredMedicines(family.ID)
		if err != nil {
			log.Printf("[MedicineExpiryJob] Failed to check family %d: %v", family.ID, err)
			continue
		}

		totalChecked++

		// 获取即将过期的药品(30天内)
		expiringMedicines, err := j.medicineService.GetExpiringMedicines(family.ID, 30)
		if err != nil {
			log.Printf("[MedicineExpiryJob] Failed to get expiring medicines for family %d: %v", family.ID, err)
			continue
		}

		if len(expiringMedicines) > 0 {
			totalUpdated++
			log.Printf("[MedicineExpiryJob] Family %d has %d expiring medicines", family.ID, len(expiringMedicines))

			// TODO: 这里可以发送微信订阅消息通知
			// 例如: j.sendExpiryNotification(family.ID, expiringMedicines)
		}
	}

	log.Printf("[MedicineExpiryJob] Completed. Checked: %d families, Updated: %d families with expiring medicines", totalChecked, totalUpdated)
}

// GetSpec 获取Cron表达式
// 每天凌晨2点执行
func (j *MedicineExpiryJob) GetSpec() string {
	return "0 0 2 * * *" // 每天2:00:00执行
}

// GetName 获取任务名称
func (j *MedicineExpiryJob) GetName() string {
	return "MedicineExpiryCheck"
}
