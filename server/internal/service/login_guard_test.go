package service

import (
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"
)

func TestLoginWindowSlides(t *testing.T) {
	var w loginWindow
	now := time.Unix(100, 0)
	for i := 0; i < 5; i++ {
		if d := w.take("a", now.Add(time.Duration(i)*time.Second)); d != 0 {
			t.Fatalf("unexpected delay %d", d)
		}
	}
	if w.take("a", now.Add(59999*time.Millisecond)) != 1 || w.take("b", now.Add(59999*time.Millisecond)) != 0 {
		t.Fatal("boundary or isolated key")
	}
	if w.take("a", now.Add(time.Minute)) != 0 || w.take("a", now.Add(time.Minute)) != 1 {
		t.Fatal("only one slot should have expired")
	}
}

func TestLoginProgressionAndReset(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.DSN = filepath.Join(t.TempDir(), "user.db")
	db, err := model.InitDB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()
	h, err := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&model.User{Username: "alice", PasswordHash: string(h)}).Error; err != nil {
		t.Fatal(err)
	}
	s := NewAuthService(db, cfg, nil, nil)
	now := time.Unix(1800000000, 123000000)
	s.now = func() time.Time { return now }
	expect := func(pass, want string) {
		t.Helper()
		u, err := s.checkPassword("alice", pass)
		if want == "ok" {
			if err != nil || u == nil {
				t.Fatalf("unexpected rejection: %v", err)
			}
			return
		}
		if u != nil {
			t.Fatal("returned user on error")
		}
		if want == "" && errors.Is(err, ErrCredentials) {
			return
		}
		var limit *LoginLimit
		if !errors.As(err, &limit) || limit.Seconds != want {
			t.Fatalf("want retry %q got %v", want, err)
		}
	}
	for _, sec := range []int64{900, 1800, 2700, 4500, 7200, 11700} {
		for i := 0; i < 4; i++ {
			expect("wrong", "")
			now = now.Add(65 * time.Second)
		}
		expect("wrong", big.NewInt(sec).String())
		now = now.Add(time.Duration(sec)*time.Second - time.Millisecond)
		expect("correct", "1")
		expect("wrong", "1")
		now = now.Add(time.Millisecond)
	}
	expect("correct", "ok")
	for i := 0; i < 4; i++ {
		expect("wrong", "")
	}
	expect("correct", "ok")
	for i := 0; i < 4; i++ {
		expect("wrong", "")
	}
	expect("wrong", "900")
	bot := NewTelegramBotService(db, NewTelegramService(), nil, nil, s)
	bot.handleBindCommand("123", "/bind alice correct", "")
	var user model.User
	if err := db.First(&user).Error; err != nil || user.TelegramChatID != "" {
		t.Fatal("binding allowed on locked account")
	}
	now = now.Add(15 * time.Minute)
	expect("correct", "ok")
	for i := 0; i < 4; i++ {
		bot.handleBindCommand("123", "/bind alice wrong", "")
	}
	expect("wrong", "900")
}

func TestNoFixedWidthLockCap(t *testing.T) {
	var state model.LoginLock
	now := time.Unix(1000, 0)
	for i := 0; i < 100; i++ {
		if err := advanceLock(&state, now); err != nil {
			t.Fatal(err)
		}
	}
	seconds, err := remainingLock(&state, now)
	// The hundredth lock lasts 900 * F(101) seconds.
	if err != nil || seconds != "515833059612435375690900" {
		t.Fatalf("100th lock seconds=%v err=%v", seconds, err)
	}
}
