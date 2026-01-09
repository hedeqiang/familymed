package scheduler

import (
	"fmt"
	"log"

	"github.com/robfig/cron/v3"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron *cron.Cron
}

// NewScheduler 创建定时任务调度器
func NewScheduler() *Scheduler {
	return &Scheduler{
		cron: cron.New(cron.WithSeconds()), // 支持秒级别的定时任务
	}
}

// AddJob 添加定时任务
// spec: cron表达式,支持秒级
//   - "0 0 * * * *"  每小时执行
//   - "0 0 0 * * *"  每天0点执行
//   - "0 */30 * * * *" 每30分钟执行
func (s *Scheduler) AddJob(name string, spec string, job func()) error {
	_, err := s.cron.AddFunc(spec, func() {
		log.Printf("[Scheduler] Running job: %s", name)
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[Scheduler] Job %s panicked: %v", name, r)
			}
		}()
		job()
		log.Printf("[Scheduler] Job %s completed", name)
	})

	if err != nil {
		return fmt.Errorf("failed to add job %s: %w", name, err)
	}

	log.Printf("[Scheduler] Job %s added with spec: %s", name, spec)
	return nil
}

// Start 启动定时任务调度器
func (s *Scheduler) Start() {
	log.Println("[Scheduler] Starting scheduler...")
	s.cron.Start()
	log.Println("[Scheduler] Scheduler started")
}

// Stop 停止定时任务调度器
func (s *Scheduler) Stop() {
	log.Println("[Scheduler] Stopping scheduler...")
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Println("[Scheduler] Scheduler stopped")
}
