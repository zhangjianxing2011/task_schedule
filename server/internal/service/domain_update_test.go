package service

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"

	"gorm.io/gorm"
)

func domainServiceFixture(t *testing.T) (*gorm.DB, *DomainService, uint) {
	t.Helper()
	cfg := &config.Config{}
	cfg.Database.DSN = filepath.Join(t.TempDir(), "domain_update.db")
	db, err := model.InitDB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	t.Cleanup(func() { pool.Close() })

	u := model.User{Username: "owner", PasswordHash: "unused"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return db, NewDomainService(db), u.ID
}

func TestUpdateDomainClearsStaleProbesAndRechecksWhenEnabled(t *testing.T) {
	db, svc, userID := domainServiceFixture(t)

	oldSSL := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	oldWhois := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	oldChecked := time.Now().Add(-time.Hour).Truncate(time.Second)
	item := model.Domain{
		UserID:         userID,
		Domain:         "old.example",
		Remark:         "legacy",
		SSLExpireAt:    &oldSSL,
		DomainExpireAt: &oldWhois,
		LastCheckedAt:  &oldChecked,
		CheckError:     "SSL: old error",
		ReminderDays:   7,
		Enabled:        true,
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}

	newSSL := time.Now().Add(720 * time.Hour).Truncate(time.Second)
	newWhois := time.Now().Add(1440 * time.Hour).Truncate(time.Second)
	checked := make(chan string, 1)
	svc.SetCheckProbes(
		func(d string) (*time.Time, error) {
			checked <- d
			return &newSSL, nil
		},
		func(d string) (*time.Time, error) {
			return &newWhois, nil
		},
	)

	raw := "  HTTPS://NEW.Example:8443/path  "
	updated, err := svc.Update(userID, item.ID, &UpdateDomainRequest{Domain: &raw})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Domain != "new.example" {
		t.Fatalf("expected cleaned domain new.example, got %q", updated.Domain)
	}
	if updated.SSLExpireAt != nil || updated.DomainExpireAt != nil || updated.LastCheckedAt != nil || updated.CheckError != "" {
		t.Fatalf("stale probe fields were not cleared synchronously: %+v", updated)
	}

	select {
	case probed := <-checked:
		if probed != "new.example" {
			t.Fatalf("expected re-check for new.example, got %q", probed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for background re-check")
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		var saved model.Domain
		if err := db.First(&saved, item.ID).Error; err != nil {
			t.Fatal(err)
		}
		if saved.LastCheckedAt != nil {
			if saved.SSLExpireAt == nil || !saved.SSLExpireAt.Equal(newSSL) ||
				saved.DomainExpireAt == nil || !saved.DomainExpireAt.Equal(newWhois) ||
				saved.CheckError != "" {
				t.Fatalf("unexpected re-check saved state: %+v", saved)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for re-check DB update")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestUpdateDomainDisabledDoesNotRecheckAndClearsStaleData(t *testing.T) {
	db, svc, userID := domainServiceFixture(t)

	oldSSL := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	item := model.Domain{
		UserID:      userID,
		Domain:      "old.example",
		SSLExpireAt: &oldSSL,
		CheckError:  "old err",
		Enabled:     true,
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}

	called := false
	svc.SetCheckProbes(
		func(string) (*time.Time, error) {
			called = true
			return nil, nil
		},
		func(string) (*time.Time, error) {
			called = true
			return nil, nil
		},
	)

	newDom := "paused.example"
	disabled := false
	updated, err := svc.Update(userID, item.ID, &UpdateDomainRequest{
		Domain:  &newDom,
		Enabled: &disabled,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Domain != "paused.example" || updated.Enabled || updated.SSLExpireAt != nil || updated.CheckError != "" {
		t.Fatalf("unexpected updated item: %+v", updated)
	}
	time.Sleep(50 * time.Millisecond)
	if called {
		t.Fatal("disabled domain should not trigger background re-check")
	}
}

func TestUpdateDomainValidationDuplicatesAndSameDomain(t *testing.T) {
	db, svc, userID := domainServiceFixture(t)

	otherUser := model.User{Username: "other", PasswordHash: "unused"}
	if err := db.Create(&otherUser).Error; err != nil {
		t.Fatal(err)
	}

	oldSSL := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	d1 := model.Domain{UserID: userID, Domain: "one.example", SSLExpireAt: &oldSSL, Enabled: true}
	d2 := model.Domain{UserID: userID, Domain: "two.example", Enabled: true}
	dOther := model.Domain{UserID: otherUser.ID, Domain: "shared.example", Enabled: true}
	for _, d := range []*model.Domain{&d1, &d2, &dOther} {
		if err := db.Create(d).Error; err != nil {
			t.Fatal(err)
		}
	}

	probed := false
	svc.SetCheckProbes(
		func(string) (*time.Time, error) { probed = true; return &oldSSL, nil },
		func(string) (*time.Time, error) { probed = true; return &oldSSL, nil },
	)

	// Same domain with different formatting should keep existing probe state and not recheck.
	sameFormatted := "  https://ONE.example/status "
	got, err := svc.Update(userID, d1.ID, &UpdateDomainRequest{Domain: &sameFormatted})
	if err != nil || got.Domain != "one.example" || got.SSLExpireAt == nil || !got.SSLExpireAt.Equal(oldSSL) {
		t.Fatalf("same-domain update failed: got=%+v err=%v", got, err)
	}
	time.Sleep(30 * time.Millisecond)
	if probed {
		t.Fatal("unchanged domain should not recheck")
	}

	// Duplicate within same user must fail.
	dup := "https://TWO.example"
	if _, err := svc.Update(userID, d1.ID, &UpdateDomainRequest{Domain: &dup}); !errors.Is(err, ErrDomainDuplicate) {
		t.Fatalf("expected ErrDomainDuplicate, got %v", err)
	}

	// Invalid formats must fail.
	for _, bad := range []string{"", "   ", "https://", "bad domain.com", strings.Repeat("a", 256) + ".com"} {
		b := bad
		if _, err := svc.Update(userID, d1.ID, &UpdateDomainRequest{Domain: &b}); !errors.Is(err, ErrDomainInvalid) {
			t.Fatalf("expected ErrDomainInvalid for %q, got %v", bad, err)
		}
	}

	// Another user having the same domain is permitted (per-user isolation).
	shared := "shared.example"
	disabled := false
	if got, err := svc.Update(userID, d2.ID, &UpdateDomainRequest{Domain: &shared, Enabled: &disabled}); err != nil || got.Domain != "shared.example" {
		t.Fatalf("cross-user domain name should be allowed: got=%+v err=%v", got, err)
	}
}

func TestCheckDomainDoesNotClobberConcurrentDomainEdit(t *testing.T) {
	db, svc, userID := domainServiceFixture(t)

	item := model.Domain{UserID: userID, Domain: "slow.example", Enabled: true}
	if err := db.Create(&item).Error; err != nil {
		t.Fatal(err)
	}

	probeStarted := make(chan struct{})
	releaseProbe := make(chan struct{})
	staleExpiry := time.Now().Add(10 * time.Hour).Truncate(time.Second)

	svc.SetCheckProbes(
		func(d string) (*time.Time, error) {
			if d == "slow.example" {
				close(probeStarted)
				<-releaseProbe
			}
			return &staleExpiry, nil
		},
		func(string) (*time.Time, error) {
			return &staleExpiry, nil
		},
	)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := svc.CheckDomain(userID, item.ID); err != nil {
			t.Errorf("CheckDomain returned error: %v", err)
		}
	}()

	<-probeStarted
	// User edits domain while slow check for slow.example is in flight (with disabled to isolate stale check).
	newDom := "fresh.example"
	disabled := false
	if _, err := svc.Update(userID, item.ID, &UpdateDomainRequest{Domain: &newDom, Enabled: &disabled}); err != nil {
		t.Fatal(err)
	}
	close(releaseProbe)
	wg.Wait()

	var saved model.Domain
	if err := db.First(&saved, item.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.Domain != "fresh.example" || saved.SSLExpireAt != nil || saved.DomainExpireAt != nil || saved.LastCheckedAt != nil {
		t.Fatalf("stale probe overwrote newly edited domain: %+v", saved)
	}
}
