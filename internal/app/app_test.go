package app_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gem_movies/internal/app"
	"gem_movies/internal/infra/config"
)

func setupTestApp(t *testing.T) *app.App {
	t.Helper()
	a, err := app.New(config.Config{
		DBPath:  ":memory:",
		GinMode: "test",
	})
	if err != nil {
		t.Fatalf("failed to create test app: %v", err)
	}
	return a
}

func TestHealthz(t *testing.T) {
	a := setupTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	a.Engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestAwardAndMovieCRUD(t *testing.T) {
	a := setupTestApp(t)

	// Create award
	awardBody, _ := json.Marshal(map[string]any{
		"name":    "奥斯卡金像奖",
		"country": "USA",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/awards", bytes.NewReader(awardBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create award expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// List awards
	req = httptest.NewRequest(http.MethodGet, "/api/v1/awards", nil)
	w = httptest.NewRecorder()
	a.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("list awards expected 200, got %d", w.Code)
	}

	// Create movie
	movieBody, _ := json.Marshal(map[string]any{
		"external_id": "1292052",
		"title":       "肖申克的救赎",
		"year":        1994,
		"rating":      9.7,
		"tags":        "剧情,犯罪",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/movies", bytes.NewReader(movieBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	a.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create movie expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Get movie by ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/movies/1", nil)
	w = httptest.NewRecorder()
	a.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("get movie expected 200, got %d", w.Code)
	}
}
