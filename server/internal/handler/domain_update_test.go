package handler

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"task-schedule-server/internal/common"
	"task-schedule-server/internal/model"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func domainUpdateFixture(t *testing.T) (*gorm.DB, *DomainHandler, *service.DomainService) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "domain_handler.db")))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.AutoMigrate(&model.Domain{}); err != nil {
		t.Fatal(err)
	}
	svc := service.NewDomainService(db)
	future := time.Now().Add(240 * time.Hour).Truncate(time.Second)
	svc.SetCheckProbes(
		func(string) (*time.Time, error) { return &future, nil },
		func(string) (*time.Time, error) { return &future, nil },
	)
	return db, NewDomainHandler(svc), svc
}

func updateDomainRequest(t *testing.T, fn gin.HandlerFunc, user uint, id, body string) common.Response {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("userId", user)
	c.Params = gin.Params{{Key: "id", Value: id}}
	c.Request = httptest.NewRequest("PUT", "/domains/"+id, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	fn(c)
	var res common.Response
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response %s: %v", w.Body.String(), err)
	}
	return res
}

func TestHandlerDomainUpdate(t *testing.T) {
	db, h, _ := domainUpdateFixture(t)
	oldSSL := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	d1 := model.Domain{UserID: 1, Domain: "alpha.example", SSLExpireAt: &oldSSL, Enabled: true}
	d2 := model.Domain{UserID: 1, Domain: "beta.example", Enabled: true}
	if err := db.Create(&d1).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&d2).Error; err != nil {
		t.Fatal(err)
	}

	// Invalid domain -> ErrCodeParam
	if res := updateDomainRequest(t, h.Update, 1, "1", `{"domain":"https://"}`); res.Code != common.ErrCodeParam {
		t.Fatalf("expected ErrCodeParam for invalid domain, got %+v", res)
	}

	// Duplicate domain -> ErrCodeConflict
	if res := updateDomainRequest(t, h.Update, 1, "1", `{"domain":"BETA.EXAMPLE"}`); res.Code != common.ErrCodeConflict {
		t.Fatalf("expected ErrCodeConflict for duplicate domain, got %+v", res)
	}

	// Valid domain edit -> Code 0 + cleaned domain + clears stale expiry before async recheck
	res := updateDomainRequest(t, h.Update, 1, "1", `{"domain":"  https://Gamma.Example:8443/home  ","remark":"主站"}`)
	if res.Code != 0 {
		t.Fatalf("expected success, got %+v", res)
	}
	dataBytes, _ := json.Marshal(res.Data)
	var updated model.Domain
	if err := json.Unmarshal(dataBytes, &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Domain != "gamma.example" || updated.Remark != "主站" {
		t.Fatalf("unexpected updated domain payload: %+v", updated)
	}

	// Wait for background re-check before temp DB closes
	deadline := time.Now().Add(3 * time.Second)
	for {
		var saved model.Domain
		if err := db.First(&saved, d1.ID).Error; err != nil {
			t.Fatal(err)
		}
		if saved.LastCheckedAt != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("background re-check did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
