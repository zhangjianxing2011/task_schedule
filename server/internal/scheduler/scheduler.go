package scheduler

import (
	"log"
	"sync"
	"time"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"
	"task-schedule-server/internal/service"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type Scheduler struct {
	mu                  sync.RWMutex
	cron                *cron.Cron
	db                  *gorm.DB
	cfg                 *config.Config
	domainService       *service.DomainService
	notifyService       *service.NotificationService
	apiMonitorService   *service.ApiMonitorService
	domainEntryID       cron.EntryID
	reminderEntryID     cron.EntryID
	currentDomainCron   string
	currentReminderCron string
	stopChan            chan struct{}
}

func NewScheduler(
	db *gorm.DB,
	cfg *config.Config,
	domainService *service.DomainService,
	notifyService *service.NotificationService,
	apiMonitorService *service.ApiMonitorService,
) *Scheduler {
	c := cron.New(
		cron.WithSeconds(),
		cron.WithLocation(config.Beijing),
		cron.WithChain(cron.Recover(cron.DefaultLogger)),
	)
	return &Scheduler{
		cron:              c,
		db:                db,
		cfg:               cfg,
		domainService:     domainService,
		notifyService:     notifyService,
		apiMonitorService: apiMonitorService,
		stopChan:          make(chan struct{}),
	}
}

func (s *Scheduler) RunDomainInspection() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Scheduler] 域名巡检捕获异常: %v", r)
		}
	}()

	log.Println("[Scheduler] 开始每日证书巡检与临近到期 WHOIS 更新...")
	var domains []model.Domain
	if err := s.db.Where("enabled = ?", true).Find(&domains).Error; err != nil {
		log.Printf("[Scheduler] 巡检查询失败: %v", err)
		return
	}

	for _, d := range domains {
		if _, err := s.domainService.CheckDomainScheduled(d.UserID, d.ID); err != nil {
			log.Printf("[Scheduler] 检测域名 %s 失败: %v", d.Domain, err)
		}
	}
	log.Printf("[Scheduler] 域名巡检完成，共检查 %d 个域名", len(domains))
}

func (s *Scheduler) RunReminderScan() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Scheduler] 到期提醒扫描捕获异常: %v", r)
		}
	}()

	log.Println("[Scheduler] 开始扫描到期提醒任务...")
	s.notifyService.CheckAndSendDomainReminders()
	s.notifyService.CheckAndSendTodoReminders()
	log.Println("[Scheduler] 到期提醒扫描完毕")
}

func (s *Scheduler) RunApiMonitorScan() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Scheduler] 接口监控扫描捕获异常: %v", r)
		}
	}()

	if s.apiMonitorService != nil {
		s.apiMonitorService.RunDueChecks()
	}
}

func (s *Scheduler) RunPreciseTodoScan() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Scheduler] 精准待办提醒扫描捕获异常: %v", r)
		}
	}()

	s.notifyService.CheckAndSendTodoReminders()
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Determine initial cron expressions (prefer DB configuration, fallback to config/defaults)
	domainCron := s.cfg.Scheduler.DomainCheckCron
	if domainCron == "" {
		domainCron = config.DefaultDomainCron
	}

	reminderCron := s.cfg.Scheduler.ReminderCheckCron
	if reminderCron == "" {
		reminderCron = "0 8 * * *" // 8:00 AM daily
	}

	// Try loading from primary user record in DB
	var u model.User
	if err := s.db.Order("id asc").First(&u).Error; err == nil {
		if u.DomainCheckCron != "" {
			domainCron = u.DomainCheckCron
		}
		if u.ReminderCheckCron != "" {
			reminderCron = u.ReminderCheckCron
		}
	}

	// 2. Validate & register domain check cron
	parsedDomain, err := ValidateCronExpression(domainCron)
	if err != nil {
		log.Printf("[Scheduler] 域名巡检 Cron 表达式 %q 校验失败 (%v)，回退至默认 0 10 * * *", domainCron, err)
		parsedDomain, _ = ValidateCronExpression(config.DefaultDomainCron)
	}
	dID, err := s.cron.AddFunc(parsedDomain.NormalizedSpec, func() {
		s.RunDomainInspection()
	})
	if err != nil {
		log.Printf("[Scheduler] 注册域名巡检任务失败: %v", err)
	} else {
		s.domainEntryID = dID
		s.currentDomainCron = parsedDomain.DisplaySpec
	}

	// 3. Validate & register reminder scan cron
	parsedReminder, err := ValidateCronExpression(reminderCron)
	if err != nil {
		log.Printf("[Scheduler] 到期提醒 Cron 表达式 %q 校验失败 (%v)，回退至默认 0 8 * * *", reminderCron, err)
		parsedReminder, _ = ValidateCronExpression("0 8 * * *")
	}
	rID, err := s.cron.AddFunc(parsedReminder.NormalizedSpec, func() {
		s.RunReminderScan()
	})
	if err != nil {
		log.Printf("[Scheduler] 注册到期提醒任务失败: %v", err)
	} else {
		s.reminderEntryID = rID
		s.currentReminderCron = parsedReminder.DisplaySpec
	}

	s.cron.Start()
	log.Printf("[Scheduler] 定时任务调度器已成功启动（北京时间） [域名巡检: %s, 下次: %v] [到期提醒: %s, 下次: %v]",
		s.currentDomainCron, s.cron.Entry(s.domainEntryID).Next.Format("2006-01-02 15:04:05"),
		s.currentReminderCron, s.cron.Entry(s.reminderEntryID).Next.Format("2006-01-02 15:04:05"),
	)

	// 4. Background ticker for API Monitor interval checks (runs every 1 minute)
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-s.stopChan:
				return
			case <-ticker.C:
				s.RunApiMonitorScan()
				s.RunPreciseTodoScan()
			}
		}
	}()

	// Domain inspections only run on schedule or an explicit initial/manual check.
	// Keep the startup catch-up for reminders and API monitors.
	go func() {
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		select {
		case <-s.stopChan:
			return
		case <-timer.C:
		}
		log.Println("[Scheduler] 启动补偿：执行提醒扫描与接口检测")
		s.RunReminderScan()
		s.RunApiMonitorScan()
	}()
}

// UpdateSchedule updates active scheduled jobs dynamically without restarting the server.
func (s *Scheduler) UpdateSchedule(domainCron, reminderCron string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Validate both expressions first before changing any state
	var parsedDomain *ParsedCron
	var parsedReminder *ParsedCron
	var err error

	if domainCron != "" {
		parsedDomain, err = ValidateCronExpression(domainCron)
		if err != nil {
			return err
		}
	}

	if reminderCron != "" {
		parsedReminder, err = ValidateCronExpression(reminderCron)
		if err != nil {
			return err
		}
	}

	// 2. Update domain check schedule if requested
	if parsedDomain != nil {
		if s.domainEntryID != 0 {
			s.cron.Remove(s.domainEntryID)
		}
		newID, err := s.cron.AddFunc(parsedDomain.NormalizedSpec, func() {
			s.RunDomainInspection()
		})
		if err != nil {
			return err
		}
		s.domainEntryID = newID
		s.currentDomainCron = parsedDomain.DisplaySpec
		nextRun := s.cron.Entry(newID).Next.Format("2006-01-02 15:04:05")
		log.Printf("[Scheduler] 域名巡检调度已动态更新: %s (下一次执行时间: %s)", s.currentDomainCron, nextRun)
	}

	// 3. Update reminder scan schedule if requested
	if parsedReminder != nil {
		if s.reminderEntryID != 0 {
			s.cron.Remove(s.reminderEntryID)
		}
		newID, err := s.cron.AddFunc(parsedReminder.NormalizedSpec, func() {
			s.RunReminderScan()
		})
		if err != nil {
			return err
		}
		s.reminderEntryID = newID
		s.currentReminderCron = parsedReminder.DisplaySpec
		nextRun := s.cron.Entry(newID).Next.Format("2006-01-02 15:04:05")
		log.Printf("[Scheduler] 到期提醒调度已动态更新: %s (下一次执行时间: %s)", s.currentReminderCron, nextRun)
	}

	return nil
}

// GetScheduleInfo returns current cron settings and next trigger times.
func (s *Scheduler) GetScheduleInfo() (domainCron, reminderCron string, nextDomainRun, nextReminderRun time.Time) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	domainCron = s.currentDomainCron
	reminderCron = s.currentReminderCron

	if s.domainEntryID != 0 {
		nextDomainRun = s.cron.Entry(s.domainEntryID).Next
	}
	if s.reminderEntryID != 0 {
		nextReminderRun = s.cron.Entry(s.reminderEntryID).Next
	}
	return
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
	close(s.stopChan)
	log.Println("[Scheduler] 定时任务调度器已停止")
}
