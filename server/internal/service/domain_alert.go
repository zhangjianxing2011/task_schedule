package service

import (
	"fmt"
	"log"
	"sync"
	"time"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"
)

// The HTTP router and scheduler have separate service instances in the same
// process. Serialize their alert checks per domain, including the log insert.
var domainAlertLocks [64]sync.Mutex

func (s *NotificationService) domainFailure(d model.Domain) {
	const kind = "domain_check_failed"
	mu := &domainAlertLocks[d.ID%uint(len(domainAlertLocks))]
	mu.Lock()
	defer mu.Unlock()
	var user model.User
	if err := s.db.First(&user, d.UserID).Error; err != nil {
		log.Printf("[Domain] 无法查询域名 %d 的通知配置: %v", d.ID, err)
		return
	}
	if user.TelegramBotToken == "" || user.TelegramChatID == "" {
		return
	}
	msg := fmt.Sprintf("⚠️ 域名检测失败\n域名：%s\n原因：%s", d.Domain, d.CheckError)
	now := time.Now().In(config.Beijing)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, config.Beijing)
	var count int64
	// Hidden logs still suppress repeats. A new cause or a failed delivery can retry.
	err := s.db.Model(&model.NotificationLog{}).Where(
		"user_id = ? AND type = ? AND target_id = ? AND success = ? AND message = ? AND sent_at >= ?",
		d.UserID, kind, d.ID, true, msg, start).Count(&count).Error
	if err != nil {
		log.Printf("[Domain] 查询域名 %d 的推送记录失败: %v", d.ID, err)
	}
	if count > 0 {
		return
	}
	// Domain names and diagnostics can contain Markdown metacharacters.
	err = s.telegram.send(user.TelegramBotToken, user.TelegramChatID, msg, "", nil)
	s.recordLog(d.UserID, kind, d.ID, d.Domain, msg, err)
}
