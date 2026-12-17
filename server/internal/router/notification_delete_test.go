package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"task-schedule-server/internal/model"
	"task-schedule-server/internal/service"
)

func TestNotificationLogDeletionIsOwnerScoped(t *testing.T) {
	db, cfg := loginFixture(t)
	var alice model.User
	if err := db.First(&alice).Error; err != nil {
		t.Fatal(err)
	}
	bob := model.User{Username: "bob", PasswordHash: alice.PasswordHash}
	if err := db.Create(&bob).Error; err != nil {
		t.Fatal(err)
	}
	rows := []model.NotificationLog{
		{UserID: alice.ID, Type: "test", SentAt: time.Now()},
		{UserID: alice.ID, Type: "domain_ssl", Success: true, TargetID: 1, SentAt: time.Now()},
		{UserID: bob.ID, Type: "domain_ssl", Success: true, TargetID: 2, SentAt: time.Now()},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	r := SetupRouter(db, cfg, nil)
	login := postAuth(r, "login", "192.0.2.15", "", validLogin)
	var session struct{ Data struct{ Token string } }
	if err := json.Unmarshal(login.Body.Bytes(), &session); err != nil || session.Data.Token == "" {
		t.Fatal("missing session")
	}

	call := func(method, path string, auth bool, want int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, "/api/notification/logs"+path, nil)
		if auth {
			req.Header.Set("Authorization", "Bearer "+session.Data.Token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d", method, path, w.Code, want)
		}
		return w.Body.Bytes()
	}
	checkList := func(path string, expectedIDs ...uint) {
		t.Helper()
		var res struct {
			Data service.NotificationLogListResponse
		}
		if err := json.Unmarshal(call(http.MethodGet, path, true, 200), &res); err != nil {
			t.Fatal(err)
		}
		if int(res.Data.Total) != len(expectedIDs) || len(res.Data.Items) != len(expectedIDs) {
			t.Fatalf("list %s total=%d items=%d", path, res.Data.Total, len(res.Data.Items))
		}
		for i, id := range expectedIDs {
			if res.Data.Items[i].ID != id {
				t.Fatalf("expected row %d, got %d", id, res.Data.Items[i].ID)
			}
		}
	}
	owned := fmt.Sprintf("/%d", rows[1].ID)
	call(http.MethodDelete, owned, false, 401)
	call(http.MethodDelete, "/0", true, 400)
	call(http.MethodDelete, "/invalid", true, 400)
	call(http.MethodDelete, fmt.Sprintf("/%d?userId=%d", rows[2].ID, bob.ID), true, 404)
	checkList("", rows[1].ID, rows[0].ID)
	call(http.MethodDelete, owned, true, 200)
	call(http.MethodDelete, owned, true, 404)
	checkList("", rows[0].ID)
	checkList("?status=success&type=domain_ssl")
	other, err := service.NewNotificationService(db, nil).ListLogs(bob.ID, 1, 10, "", "", "", "", "")
	if err != nil || other.Total != 1 || len(other.Items) != 1 || other.Items[0].ID != rows[2].ID {
		t.Fatal("other user's logs changed")
	}
}
