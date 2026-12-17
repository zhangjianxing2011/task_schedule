package handler

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"task-schedule-server/internal/model"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func domainRemarkFixture(t *testing.T) (*gorm.DB, *DomainHandler) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "domains.db")))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	// Simulate a database created before the remark column existed.
	if err := db.Exec("CREATE TABLE domains (id integer primary key autoincrement, user_id integer not null, domain text not null)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO domains (user_id,domain) VALUES (1,'existing.example')").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Domain{}); err != nil {
		t.Fatal(err)
	}
	return db, NewDomainHandler(service.NewDomainService(db))
}

func domainRequest(t *testing.T, fn gin.HandlerFunc, user uint, body string, wantCode int) json.RawMessage {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("userId", user)
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	c.Request = httptest.NewRequest("POST", "/domains", strings.NewReader(body))
	fn(c)
	var res struct {
		Code int
		Data json.RawMessage
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || res.Code != wantCode {
		t.Fatalf("unexpected response: %s", w.Body.String())
	}
	return res.Data
}

func assertDomainRemark(t *testing.T, data json.RawMessage, want string) {
	t.Helper()
	var domain struct {
		Remark *string `json:"remark"`
	}
	if err := json.Unmarshal(data, &domain); err != nil || domain.Remark == nil || *domain.Remark != want {
		t.Fatalf("expected remark %q in %s", want, data)
	}
}

func TestDomainRemarkMigrationAndEditing(t *testing.T) {
	_, h := domainRemarkFixture(t)
	checkList := func(want string) {
		t.Helper()
		var page struct{ Items []json.RawMessage }
		data := domainRequest(t, h.List, 1, "", 0)
		if err := json.Unmarshal(data, &page); err != nil || len(page.Items) != 1 {
			t.Fatalf("unexpected domain list: %s", data)
		}
		assertDomainRemark(t, page.Items[0], want)
	}
	checkList("")
	assertDomainRemark(t, domainRequest(t, h.Update, 1, `{"remark":"  客户门户  "}`, 0), "客户门户")
	domainRequest(t, h.Update, 2, `{"remark":"wrong user"}`, 50000)
	domainRequest(t, h.Update, 1, `{"enabled":false}`, 0)
	domainRequest(t, h.Update, 1, `{"remark":"`+strings.Repeat("字", 501)+`"}`, 40000)
	checkList("客户门户")
	domainRequest(t, h.Update, 1, `{"remark":""}`, 0)
	checkList("")
}

func TestDomainRemarkCreation(t *testing.T) {
	db, h := domainRemarkFixture(t)
	// Keep the asynchronous initial TLS/WHOIS check offline. Collection and
	// count queries still read the actual SQLite database.
	err := db.Callback().Query().Before("gorm:query").Register("test:skip-initial-check", func(tx *gorm.DB) {
		if _, ok := tx.Statement.Dest.(*model.Domain); ok {
			tx.AddError(gorm.ErrRecordNotFound)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	domainRequest(t, h.Create, 1, `{"domain":"toolong.example","remark":"`+strings.Repeat("字", 501)+`"}`, 40000)
	data := domainRequest(t, h.Create, 1, `{"domain":"new.example","remark":"  生产站点 "}`, 0)
	assertDomainRemark(t, data, "生产站点")
	var stored string
	err = db.Raw("SELECT remark FROM domains WHERE domain = ?", "new.example").Scan(&stored).Error
	if err != nil || stored != "生产站点" {
		t.Fatalf("stored remark = %q, error = %v", stored, err)
	}
}
