package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"dune-api/models"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"encoding/json"
)



func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open db now: %v", err)
	}
	db.AutoMigrate(&models.Agent{}, &models.SpiceLog{})
	return setupRouter(db, []byte("test-secret"))
}

func TestNoToken(t *testing.T) {
	r := setupTestRouter(t)
	req := httptest.NewRequest("GET", "/agents/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d (body: %s)", w.Code, w.Body.String())
	}
}

func TestRegister(t *testing.T) {
	r := setupTestRouter(t)
	body := `{"codename":"muaddib","house":"atreides","password":"dessertpower123"}`
	req := httptest.NewRequest("POST", "/agents/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (body: %s)", w.Code, w.Body.String())
	}
	req2 := httptest.NewRequest("POST", "/agents/register", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d (body: %s)", w2.Code, w2.Body.String())
	}
}

func TestLoginAndGetMe(t *testing.T) {
	r := setupTestRouter(t)
	body := `{"codename": "ladyjess","house":"harkonnen","password":"preggocummer123"}`
	req := httptest.NewRequest("POST", "/agents/register", strings.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (body: %s)", w.Code, w.Body.String())
	}
	loginBody := `{"codename":"ladyjess", "password":"preggocummer123"}`
	req2 := httptest.NewRequest("POST", "/agents/login", strings.NewReader(loginBody))
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body: %s)", w2.Code, w2.Body.String())
	}
	var loginResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("failed to decode token: %v", err)
	}
	if loginResp.Token == "" {
		t.Fatalf("token cannot be empty")
	}
	req3 := httptest.NewRequest("GET", "/agents/me", nil)
	req3.Header.Set("Authorization", "Bearer "+loginResp.Token)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 on /agents/me got %d (body: %s)", w3.Code, w3.Body.String())
	}
}