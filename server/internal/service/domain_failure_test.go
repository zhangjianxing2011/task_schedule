package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"
)

type domainAlertTransport func(*http.Request) (*http.Response, error)

func (f domainAlertTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDomainFailuresAndRecovery(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.DSN = filepath.Join(t.TempDir(), "domain.db")
	db, err := model.InitDB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()
	u := model.User{Username: "owner", PasswordHash: "unused", TelegramChatID: "chat1", TelegramBotToken: "test-only"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(20 * time.Hour).Truncate(time.Second)
	item := model.Domain{Domain: "test.invalid", UserID: u.ID, Enabled: true, SSLExpireAt: &old}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}
	var sent []telegramSendMessagePayload
	telegram := &TelegramService{client: &http.Client{Transport: domainAlertTransport(func(req *http.Request) (*http.Response, error) {
		var p telegramSendMessagePayload
		if err := json.NewDecoder(req.Body).Decode(&p); err != nil {
			return nil, err
		}
		sent = append(sent, p)
		code := 200
		if len(sent) == 1 {
			code = 503
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})}}
	svc := NewDomainService(db)
	svc.notify = NewNotificationService(db, telegram)
	svc.sslCheck = func(string) (*time.Time, error) { return nil, context.DeadlineExceeded }
	next := old.Add(48 * time.Hour)
	svc.whoisCheck = func(string) (*time.Time, error) { return &next, nil }
	check := func() *model.Domain {
		t.Helper()
		d, err := svc.CheckDomain(u.ID, item.ID)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := check()
	if !strings.Contains(d.CheckError, "超时") || !d.SSLExpireAt.Equal(old) || !d.DomainExpireAt.Equal(next) {
		t.Fatalf("incorrect partial result: %+v", d)
	}
	check()
	check()
	if len(sent) != 2 || sent[1].ChatID != "chat1" || !strings.Contains(sent[1].Text, "test.invalid") || !strings.Contains(sent[1].Text, "SSL") {
		t.Fatalf("expected failed delivery then one success, got %+v", sent)
	}
	var logs []model.NotificationLog
	if err = db.Order("id").Find(&logs).Error; err != nil || len(logs) != 2 || logs[0].Success || !logs[1].Success || logs[1].Type != "domain_check_failed" || logs[1].TargetID != item.ID || logs[1].UserID != u.ID {
		t.Fatalf("log failure: %v %v", logs, err)
	}
	svc.sslCheck = func(string) (*time.Time, error) { return &next, nil }
	svc.whoisCheck = func(string) (*time.Time, error) { return nil, errors.New("parse_error") }
	if got := check(); !strings.Contains(got.CheckError, "WHOIS") || len(sent) != 3 {
		t.Fatal("missing WHOIS failure")
	}
	svc.whoisCheck = svc.sslCheck
	if got := check(); got.CheckError != "" || len(sent) != 3 {
		t.Fatal("unexpected alert on success")
	}
	if err = db.Model(&item).Update("enabled", false).Error; err != nil {
		t.Fatal(err)
	}
	svc.sslCheck = func(string) (*time.Time, error) { return nil, fmt.Errorf("offline") }
	check()
	if len(sent) != 3 {
		t.Fatal("disabled monitor notified")
	}
}

func TestDomainProbesTimeBoundAndPanic(t *testing.T) {
	blocked := make(chan struct{})
	defer close(blocked)
	a, b := runProbes("test.invalid", 20*time.Millisecond, func(string) (*time.Time, error) { <-blocked; return nil, nil }, func(string) (*time.Time, error) { panic("unexpected reply") })
	if !errors.Is(a.err, context.DeadlineExceeded) || b.err == nil || errors.Is(b.err, context.DeadlineExceeded) {
		t.Fatalf("results: %v %v", a.err, b.err)
	}
}
