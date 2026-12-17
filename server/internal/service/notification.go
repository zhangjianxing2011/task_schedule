package service

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"task-schedule-server/internal/model"

	"gorm.io/gorm"
)

type NotificationService struct {
	db       *gorm.DB
	telegram *TelegramService
}

func NewNotificationService(db *gorm.DB, telegram *TelegramService) *NotificationService {
	return &NotificationService{
		db:       db,
		telegram: telegram,
	}
}

type NotificationLogListResponse struct {
	Total int64                   `json:"total"`
	Items []model.NotificationLog `json:"items"`
}

type DashboardStatsResponse struct {
	DomainTotal        int64 `json:"domainTotal"`
	DomainExpiringSoon int64 `json:"domainExpiringSoon"` // Expiring within 30 days
	TodoPending        int64 `json:"todoPending"`
	TodoExpiringSoon   int64 `json:"todoExpiringSoon"` // Expiring within 7 days
	TotpCount          int64 `json:"totpCount"`
	ApiMonitorTotal    int64 `json:"apiMonitorTotal"`
	ApiMonitorFailed   int64 `json:"apiMonitorFailed"`
	NotifyTodayCount   int64 `json:"notifyTodayCount"`
}

// SendTest sends a test message to user's Telegram
func (s *NotificationService) SendTest(userID uint) error {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}

	if user.TelegramBotToken == "" || user.TelegramChatID == "" {
		return errors.New("请先填写并保存 Telegram Bot Token 与 Chat ID")
	}

	testMsg := fmt.Sprintf(
		"🔔 *测试通知*\n━━━━━━━━━━━━━━\n你好 %s！\n恭喜你，你的 Telegram Bot 通知通道已成功连接！\n发送时间: %s\n━━━━━━━━━━━━━━\n祝你使用愉快 🎉",
		user.Username,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	err := s.telegram.SendMessage(user.TelegramBotToken, user.TelegramChatID, testMsg)

	// Record log
	logEntry := model.NotificationLog{
		UserID:     userID,
		Type:       "test",
		TargetID:   0,
		TargetName: "测试通知",
		Message:    testMsg,
		Success:    err == nil,
		SentAt:     time.Now(),
	}
	if err != nil {
		logEntry.ErrorMsg = err.Error()
	}
	s.db.Create(&logEntry)

	return err
}

// hasNotifiedToday checks if the user has already received a notification for this item today
func (s *NotificationService) hasNotifiedToday(userID uint, nType string, targetID uint) bool {
	todayStart := time.Now().Truncate(24 * time.Hour)
	var count int64
	s.db.Model(&model.NotificationLog{}).
		Where("user_id = ? AND type = ? AND target_id = ? AND sent_at >= ? AND success = ?",
			userID, nType, targetID, todayStart, true).
		Count(&count)
	return count > 0
}

// CheckAndSendDomainReminders inspects all enabled domains and triggers Telegram messages if expiring
func (s *NotificationService) CheckAndSendDomainReminders() {
	var domains []model.Domain
	if err := s.db.Preload("User").Where("enabled = ?", true).Find(&domains).Error; err != nil {
		log.Printf("[Scheduler] 查询域名失败: %v", err)
		return
	}

	now := time.Now()

	for _, d := range domains {
		if d.User.TelegramBotToken == "" || d.User.TelegramChatID == "" {
			continue
		}

		reminderDays := d.ReminderDays
		if reminderDays <= 0 {
			reminderDays = 7
		}

		// 1. SSL Certificate Expiration Check
		if d.SSLExpireAt != nil {
			remainingHours := d.SSLExpireAt.Sub(now).Hours()
			remainingDays := int(remainingHours / 24)

			if remainingDays <= reminderDays && !s.hasNotifiedToday(d.UserID, "domain_ssl", d.ID) {
				msg := fmt.Sprintf(
					"⚠️ *域名 SSL 证书即将到期*\n━━━━━━━━━━━━━━\n*域名*: `%s`\n*到期时间*: %s\n*剩余天数*: %d 天\n━━━━━━━━━━━━━━\n请及时续签证书，避免影响网站正常访问！",
					d.Domain,
					d.SSLExpireAt.Format("2006-01-02 15:04"),
					remainingDays,
				)

				err := s.telegram.SendMessage(d.User.TelegramBotToken, d.User.TelegramChatID, msg)
				s.recordLog(d.UserID, "domain_ssl", d.ID, d.Domain, msg, err)
			}
		}

		// 2. Domain WHOIS Expiration Check
		if d.DomainExpireAt != nil {
			remainingHours := d.DomainExpireAt.Sub(now).Hours()
			remainingDays := int(remainingHours / 24)

			if remainingDays <= reminderDays && !s.hasNotifiedToday(d.UserID, "domain_whois", d.ID) {
				msg := fmt.Sprintf(
					"🚨 *域名注册即将到期*\n━━━━━━━━━━━━━━\n*域名*: `%s`\n*到期时间*: %s\n*剩余天数*: %d 天\n━━━━━━━━━━━━━━\n请及时前往域名服务商续费，避免域名被抢注！",
					d.Domain,
					d.DomainExpireAt.Format("2006-01-02 15:04"),
					remainingDays,
				)

				err := s.telegram.SendMessage(d.User.TelegramBotToken, d.User.TelegramChatID, msg)
				s.recordLog(d.UserID, "domain_whois", d.ID, d.Domain, msg, err)
			}
		}
	}
}

// CheckAndSendTodoReminders inspects all pending un-reminded TODOs and triggers Telegram messages (only reminds once)
func (s *NotificationService) CheckAndSendTodoReminders() {
	var todos []model.Todo
	if err := s.db.Preload("User").Where("status = ? AND reminded_at IS NULL", "pending").Find(&todos).Error; err != nil {
		log.Printf("[Scheduler] 查询待办失败: %v", err)
		return
	}

	now := time.Now()

	for _, t := range todos {
		if t.User.TelegramBotToken == "" || t.User.TelegramChatID == "" {
			continue
		}

		shouldRemind := false
		var remindTypeLabel string

		if t.RemindAt != nil {
			// Precise minute-level reminder
			if now.After(*t.RemindAt) || now.Equal(*t.RemindAt) {
				shouldRemind = true
				remindTypeLabel = "定时精准提醒"
			}
		} else {
			// Coarse reminder by ReminderDays
			reminderDays := t.ReminderDays
			if reminderDays <= 0 {
				reminderDays = 3
			}
			remainingHours := t.ExpireAt.Sub(now).Hours()
			remainingDays := int(remainingHours / 24)
			if remainingDays <= reminderDays {
				shouldRemind = true
				remindTypeLabel = "到期提醒"
			}
		}

		if shouldRemind {
			remindTimeStr := "-"
			if t.RemindAt != nil {
				remindTimeStr = t.RemindAt.Format("2006-01-02 15:04")
			}
			expireTimeStr := t.ExpireAt.Format("2006-01-02 15:04")
			if t.ExpireAt.Hour() == 0 && t.ExpireAt.Minute() == 0 && t.ExpireAt.Second() == 0 {
				expireTimeStr = t.ExpireAt.Format("2006-01-02")
			}

			desc := strings.TrimSpace(t.Description)
			if desc == "" {
				desc = "无"
			}

			msg := fmt.Sprintf(
				"⏰ *待办事项%s*\n━━━━━━━━━━━━━━\n*事项*: %s\n*分类*: %s\n*提醒时间*: %s\n*到期时间*: %s\n*详细说明*: %s\n━━━━━━━━━━━━━━\n⚠️ 该事项已按设置时间执行单次提醒，请及时处理！",
				remindTypeLabel,
				t.Title,
				t.Category,
				remindTimeStr,
				expireTimeStr,
				desc,
			)

			err := s.telegram.SendMessage(t.User.TelegramBotToken, t.User.TelegramChatID, msg)
			s.recordLog(t.UserID, "todo", t.ID, t.Title, msg, err)

			if err == nil {
				nowTime := time.Now()
				t.RemindedAt = &nowTime
				s.db.Model(&model.Todo{}).Where("id = ?", t.ID).Update("reminded_at", nowTime)
				log.Printf("[Scheduler] 待办事项 [%s] (ID: %d) 精准提醒推送成功", t.Title, t.ID)
			}
		}
	}
}

func (s *NotificationService) recordLog(userID uint, nType string, targetID uint, targetName string, message string, err error) {
	logItem := model.NotificationLog{
		UserID:     userID,
		Type:       nType,
		TargetID:   targetID,
		TargetName: targetName,
		Message:    message,
		Success:    err == nil,
		SentAt:     time.Now(),
	}
	if err != nil {
		logItem.ErrorMsg = err.Error()
	}
	s.db.Create(&logItem)
}

func parseLogTimeParam(s string, isEnd bool) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	formats := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, s, time.Local); err == nil {
			if isEnd && f == "2006-01-02" {
				return t.Add(23*time.Hour + 59*time.Minute + 59*time.Second), true
			}
			return t, true
		}
	}
	return time.Time{}, false
}

// Hidden rows still count toward daily reminder deduplication and send totals.
func (s *NotificationService) visibleLogs(userID uint) *gorm.DB {
	return s.db.Model(&model.NotificationLog{}).Where("user_id = ? AND hidden_at IS NULL", userID)
}

func (s *NotificationService) DeleteLog(userID, logID uint) error {
	result := s.visibleLogs(userID).Where("id = ?", logID).Update("hidden_at", time.Now())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *NotificationService) ListLogs(userID uint, page, pageSize int, status, nType, startTime, endTime, keyword string) (*NotificationLogListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	query := s.visibleLogs(userID)

	if status == "success" {
		query = query.Where("success = ?", true)
	} else if status == "failed" {
		query = query.Where("success = ?", false)
	}

	if nType != "" && nType != "all" {
		query = query.Where("type = ?", nType)
	}

	if keyword != "" {
		query = query.Where("(target_name LIKE ? OR message LIKE ?)", "%"+keyword+"%", "%"+keyword+"%")
	}

	if tStart, ok := parseLogTimeParam(startTime, false); ok {
		query = query.Where("sent_at >= ?", tStart)
	}
	if tEnd, ok := parseLogTimeParam(endTime, true); ok {
		query = query.Where("sent_at <= ?", tEnd)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.NotificationLog
	offset := (page - 1) * pageSize
	if err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, err
	}

	return &NotificationLogListResponse{
		Total: total,
		Items: items,
	}, nil
}

func (s *NotificationService) GetDashboardStats(userID uint) (*DashboardStatsResponse, error) {
	var resp DashboardStatsResponse
	now := time.Now()
	soon30Days := now.Add(30 * 24 * time.Hour)
	soon7Days := now.Add(7 * 24 * time.Hour)
	todayStart := now.Truncate(24 * time.Hour)

	// Domains
	s.db.Model(&model.Domain{}).Where("user_id = ?", userID).Count(&resp.DomainTotal)
	s.db.Model(&model.Domain{}).Where("user_id = ? AND ((ssl_expire_at IS NOT NULL AND ssl_expire_at <= ?) OR (domain_expire_at IS NOT NULL AND domain_expire_at <= ?))", userID, soon30Days, soon30Days).Count(&resp.DomainExpiringSoon)

	// Todos
	s.db.Model(&model.Todo{}).Where("user_id = ? AND status = ?", userID, "pending").Count(&resp.TodoPending)
	s.db.Model(&model.Todo{}).Where("user_id = ? AND status = ? AND expire_at <= ?", userID, "pending", soon7Days).Count(&resp.TodoExpiringSoon)

	// TOTP
	s.db.Model(&model.TotpAccount{}).Where("user_id = ?", userID).Count(&resp.TotpCount)

	// API Monitors
	s.db.Model(&model.ApiMonitor{}).Where("user_id = ?", userID).Count(&resp.ApiMonitorTotal)
	s.db.Model(&model.ApiMonitor{}).Where("user_id = ? AND enabled = ? AND last_status = ?", userID, true, "failed").Count(&resp.ApiMonitorFailed)

	// Notifications sent today
	s.db.Model(&model.NotificationLog{}).Where("user_id = ? AND sent_at >= ?", userID, todayStart).Count(&resp.NotifyTodayCount)

	return &resp, nil
}
