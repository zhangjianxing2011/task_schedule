package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"
)

func loginFixture(t *testing.T) (*gorm.DB, *config.Config) {
	t.Helper()
	t.Setenv("TRUSTED_PROXY_CIDRS", "")
	cfg := &config.Config{}
	cfg.Server.Mode = "release"
	cfg.JWT.Secret = "isolated-test"
	cfg.JWT.Expire = time.Hour
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = filepath.Join(t.TempDir(), "isolated.db")
	db, err := model.InitDB(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	t.Cleanup(func() { pool.Close() })
	h, err := bcrypt.GenerateFromPassword([]byte("valid-pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&model.User{Username: "alice", PasswordHash: string(h)}).Error; err != nil {
		t.Fatal(err)
	}
	return db, cfg
}

func postAuth(r http.Handler, path, ip, forwarded, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/auth/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", forwarded)
	req.RemoteAddr = ip + ":3456"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

const validLogin = `{"username":"alice","password":"valid-pass"}`
const badLogin = `{"username":"alice","password":"wrong"}`

func TestRegistrationClosed(t *testing.T) {
	db, cfg := loginFixture(t)
	w := postAuth(SetupRouter(db, cfg, nil), "register", "192.0.2.5", "", `{"username":"newuser","password":"valid-pass"}`)
	var n int64
	if err := db.Model(&model.User{}).Count(&n).Error; err != nil || n != 1 || w.Code != 403 {
		t.Fatalf("registration: %d, users=%d, dbErr=%v", w.Code, n, err)
	}
}

func TestIPBudgetBeforeParsingAndNoSpoofing(t *testing.T) {
	db, cfg := loginFixture(t)
	r := SetupRouter(db, cfg, nil)
	for i := 0; i < 5; i++ {
		if w := postAuth(r, "login", "192.0.2.1", fmt.Sprintf("198.51.100.%d", i+1), "{"); w.Code == 429 {
			t.Fatalf("early limit %d", i)
		}
	}
	w := postAuth(r, "login", "192.0.2.1", "198.51.100.9", validLogin)
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatalf("sixth request HTTP %d", w.Code)
	}
	w = postAuth(r, "login", "192.0.2.2", "198.51.100.9", validLogin)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"token":`) {
		t.Fatalf("second IP HTTP %d", w.Code)
	}
}

func TestFiveFailuresAcrossIPsPersistAfterRestart(t *testing.T) {
	db, cfg := loginFixture(t)
	r := SetupRouter(db, cfg, nil)
	for i := 1; i <= 5; i++ {
		w := postAuth(r, "login", fmt.Sprintf("192.0.2.%d", i), "", badLogin)
		if i < 5 && w.Code == 429 {
			t.Fatal("locked early")
		}
		if i == 5 && (w.Code != 429 || w.Header().Get("Retry-After") != "900") {
			t.Errorf("fifth failure HTTP %d, retry %q", w.Code, w.Header().Get("Retry-After"))
		}
	}
	w := postAuth(SetupRouter(db, cfg, nil), "login", "192.0.2.9", "", validLogin)
	var data struct {
		Code    int
		Message string
	}
	json.Unmarshal(w.Body.Bytes(), &data)
	if w.Code != 429 || data.Code != 42900 || data.Message == "" || strings.Contains(w.Body.String(), `"token":`) {
		t.Fatalf("restart lock status=%d code=%d", w.Code, data.Code)
	}
}

func TestConcurrentFailuresOnlyFourOrdinaryRejections(t *testing.T) {
	db, cfg := loginFixture(t)
	r := SetupRouter(db, cfg, nil)
	var wg sync.WaitGroup
	codes := make(chan int, 12)
	for i := 0; i < 12; i++ {
		wg.Go(func() { codes <- postAuth(r, "login", fmt.Sprintf("192.0.2.%d", i+1), "", badLogin).Code })
	}
	wg.Wait()
	close(codes)
	var denied, locked int
	for code := range codes {
		switch code {
		case 401:
			denied++
		case 429:
			locked++
		}
	}
	if denied != 4 || locked != 8 {
		t.Fatalf("401=%d 429=%d", denied, locked)
	}
}

func TestTrustedProxySeparatesClients(t *testing.T) {
	db, cfg := loginFixture(t)
	t.Setenv("TRUSTED_PROXY_CIDRS", "10.1.1.0/24")
	r := SetupRouter(db, cfg, nil)
	for i := 0; i < 5; i++ {
		if w := postAuth(r, "login", "10.1.1.2", "192.0.2.3", validLogin); w.Code != 200 {
			t.Fatalf("allowed login %d got %d", i, w.Code)
		}
	}
	if w := postAuth(r, "login", "10.1.1.2", "192.0.2.3", validLogin); w.Code != 429 {
		t.Fatalf("sixth login got %d", w.Code)
	}
	if w := postAuth(r, "login", "10.1.1.2", "192.0.2.4", validLogin); w.Code != 200 {
		t.Fatalf("independent client got %d", w.Code)
	}
}
