package service

import (
	"sync/atomic"
	"testing"
	"time"

	"task-schedule-server/internal/model"
)

func TestCheckDomainScheduledSkipsWHOISOutsideReminderWindow(t *testing.T) {
	db, svc, userID := domainServiceFixture(t)
	// Keep the value safely inside the nine-day bucket because the scheduler
	// compares whole days and the check itself runs a few milliseconds later.
	existingExpiry := time.Now().Add(9*24*time.Hour + time.Hour).Truncate(time.Second)
	item := model.Domain{UserID: userID, Domain: "cached.example", DomainExpireAt: &existingExpiry, ReminderDays: 7, Enabled: true}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}

	var sslCalls, whoisCalls atomic.Int32
	svc.SetCheckProbes(
		func(string) (*time.Time, error) {
			sslCalls.Add(1)
			return nil, nil
		},
		func(string) (*time.Time, error) {
			whoisCalls.Add(1)
			return &existingExpiry, nil
		},
	)
	got, err := svc.CheckDomainScheduled(userID, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sslCalls.Load() != 1 || whoisCalls.Load() != 0 {
		t.Fatalf("scheduled probes = SSL:%d WHOIS:%d, want SSL:1 WHOIS:0", sslCalls.Load(), whoisCalls.Load())
	}
	if got.DomainExpireAt == nil || !got.DomainExpireAt.Equal(existingExpiry) {
		t.Fatalf("scheduled check changed cached WHOIS expiry: %+v", got.DomainExpireAt)
	}
}

func TestCheckDomainScheduledFetchesMissingWHOIS(t *testing.T) {
	db, svc, userID := domainServiceFixture(t)
	item := model.Domain{UserID: userID, Domain: "missing.example", ReminderDays: 7, Enabled: true}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}
	expectedExpiry := time.Now().Add(30 * 24 * time.Hour).Truncate(time.Second)
	var whoisCalls atomic.Int32
	svc.SetCheckProbes(
		func(string) (*time.Time, error) { return nil, nil },
		func(string) (*time.Time, error) {
			whoisCalls.Add(1)
			return &expectedExpiry, nil
		},
	)
	got, err := svc.CheckDomainScheduled(userID, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if whoisCalls.Load() != 1 || got.DomainExpireAt == nil || !got.DomainExpireAt.Equal(expectedExpiry) {
		t.Fatalf("scheduled check did not fetch missing WHOIS: calls=%d expiry=%v", whoisCalls.Load(), got.DomainExpireAt)
	}
}
