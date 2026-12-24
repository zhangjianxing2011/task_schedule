package service

import (
	"testing"
	"time"

	"task-schedule-server/internal/model"
)

func TestShouldRefreshWhois(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		reminderDays int
		expireInDays int
		hasExpiry    bool
		wantRefresh  bool
	}{
		{name: "missing expiry", reminderDays: 7, hasExpiry: false, wantRefresh: true},
		{name: "nine days with seven day reminder skips", reminderDays: 7, expireInDays: 9, hasExpiry: true, wantRefresh: false},
		{name: "eight days refreshes one day early", reminderDays: 7, expireInDays: 8, hasExpiry: true, wantRefresh: true},
		{name: "at reminder threshold uses stored expiry", reminderDays: 7, expireInDays: 7, hasExpiry: true, wantRefresh: false},
		{name: "invalid reminder uses seven days", reminderDays: 0, expireInDays: 8, hasExpiry: true, wantRefresh: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := model.Domain{ReminderDays: tt.reminderDays}
			if tt.hasExpiry {
				expiry := now.Add(time.Duration(tt.expireInDays) * 24 * time.Hour)
				item.DomainExpireAt = &expiry
			}
			if got := shouldRefreshWhois(item, now); got != tt.wantRefresh {
				t.Fatalf("shouldRefreshWhois() = %v, want %v", got, tt.wantRefresh)
			}
		})
	}
}
