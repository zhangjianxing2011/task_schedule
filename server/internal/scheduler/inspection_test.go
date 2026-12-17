package scheduler

import (
	"path/filepath"
	"task-schedule-server/config"
	"task-schedule-server/internal/model"
	"testing"
)

func TestInspectionDefaultBeijing(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.DSN = filepath.Join(t.TempDir(), "scheduler.db")
	db, err := model.InitDB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()
	if err := db.Create(&model.User{Username: "test", PasswordHash: "unused"}).Error; err != nil {
		t.Fatal(err)
	}
	s := NewScheduler(db, cfg, nil, nil, nil)
	s.Start()
	defer s.Stop()
	d, r, next, _ := s.GetScheduleInfo()
	_, offset := next.Zone()
	if d != "0 10 * * *" || r != "0 8 * * *" || next.Hour() != 10 || next.Minute() != 0 || offset != 8*3600 || next.Location().String() != "Asia/Shanghai" {
		t.Fatalf("domain=%q reminder=%q next=%s zone=%s", d, r, next, next.Location())
	}
	if err := s.UpdateSchedule("0 10 * * *", "0 8 * * *"); err != nil {
		t.Fatal(err)
	}
	_, _, next, _ = s.GetScheduleInfo()
	if next.UTC().Hour() != 2 || next.Hour() != 10 {
		t.Fatalf("wrong time after update: %s", next)
	}
}
