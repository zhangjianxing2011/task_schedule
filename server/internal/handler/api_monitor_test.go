package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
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

func monitorTestRoutes(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err = db.AutoMigrate(&model.ApiMonitor{}); err != nil {
		t.Fatal(err)
	}
	h := NewApiMonitorHandler(service.NewApiMonitorService(db, nil))
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("userId", uint(5)) })
	r.POST("/api-monitors/test", h.TestDirect)
	r.POST("/api-monitors", h.Create)
	r.PUT("/api-monitors/:id", h.Update)
	return r, db
}

func monitorRequest(t *testing.T, r http.Handler, method, path, rawURL string) common.Response {
	t.Helper()
	body, err := json.Marshal(map[string]string{"url": rawURL, "name": "test"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var res common.Response
	if err = json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	return res
}

func TestMonitorTestAndCreateUseSameURL(t *testing.T) {
	r, db := monitorTestRoutes(t)
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != "/Check?a=x%2By&n=1" {
			t.Errorf("request changed: %q", r.RequestURI)
		}
		w.WriteHeader(200)
	}))
	defer local.Close()
	for _, raw := range []string{" \t" + local.URL + "/Check?a=x%2By&n=1\n", strings.Replace(local.URL, "://", "\\://", 1) + "/Check?a=x%2By&n=1"} {
		res := monitorRequest(t, r, "POST", "/api-monitors/test", raw)
		if res.Code != 0 {
			t.Errorf("test rejected: %s", res.Message)
			continue
		}
		data := res.Data.(map[string]any)
		if data["success"] != true {
			t.Errorf("test failed: %v", data["errorMsg"])
		}
	}
	target := local.URL + "/Check?a=x%2By&n=1"
	res := monitorRequest(t, r, "POST", "/api-monitors", "  "+target+"  ")
	if res.Code != 0 {
		t.Fatalf("create rejected: %s", res.Message)
	}
	// Creation starts an asynchronous check. Wait for it before closing the server.
	deadline := time.Now().Add(3 * time.Second)
	for {
		var saved model.ApiMonitor
		if err := db.First(&saved).Error; err != nil {
			t.Fatal(err)
		}
		if saved.LastCheckAt != nil {
			if saved.URL != target || saved.LastStatus != "healthy" {
				t.Errorf("stored URL=%q, status=%q", saved.URL, saved.LastStatus)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("initial check did not finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestMonitorInvalidURL(t *testing.T) {
	r, db := monitorTestRoutes(t)
	m := model.ApiMonitor{UserID: 5, Name: "initial", URL: "https://original.example/status"}
	if err := db.Create(&m).Error; err != nil {
		t.Fatal(err)
	}
	for _, route := range []struct{ method, path string }{{"POST", "/api-monitors/test"}, {"POST", "/api-monitors"}, {"PUT", "/api-monitors/1"}} {
		res := monitorRequest(t, r, route.method, route.path, "   ")
		if res.Code != common.ErrCodeParam || !strings.Contains(res.Message, "URL") || strings.Contains(res.Message, "Field validation") {
			t.Errorf("%s %s: %d %q", route.method, route.path, res.Code, res.Message)
		}
	}
	var stored []model.ApiMonitor
	if err := db.Find(&stored).Error; err != nil || len(stored) != 1 || stored[0].URL != m.URL || stored[0].Name != m.Name {
		t.Fatalf("invalid URL changed saved data: %v", err)
	}
	res := monitorRequest(t, r, "PUT", "/api-monitors/1", "  api.example.org:8443/Check?a=x%2By  ")
	if res.Code != 0 || res.Data.(map[string]any)["url"] != "https://api.example.org:8443/Check?a=x%2By" {
		t.Errorf("valid URL was not normalized")
	}
}
