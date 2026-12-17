package service

import (
	"path/filepath"
	"testing"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"
)

func TestDeletedNotificationStillSuppressesDuplicate(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.DSN = filepath.Join(t.TempDir(), "notifications.db")
	db, err := model.InitDB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	user := model.User{Username: "test"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	s := NewNotificationService(db, nil)
	s.recordLog(user.ID, "domain_ssl", 42, "example.com", "expiration reminder", nil)
	var row model.NotificationLog
	if err := db.First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteLog(user.ID, row.ID); err != nil {
		t.Fatal(err)
	}
	if !s.hasNotifiedToday(user.ID, row.Type, row.TargetID) {
		t.Fatal("deleting a log should not re-enable same-day reminders")
	}
	stats, err := s.GetDashboardStats(user.ID)
	if err != nil || stats.NotifyTodayCount != 1 {
		t.Fatal("dashboard must retain the actual number of sends")
	}
}
