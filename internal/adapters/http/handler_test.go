package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"task-manager/internal/adapters/persistence"
	"task-manager/internal/application/services"
)

func TestPostTaskHandler_Success(t *testing.T) {
	store := persistence.NewStore()
	svc := services.NewTaskService(store)

	reqBody := map[string]interface{}{
		"title":       "Minha tarefa",
		"description": "Descrição",
		"deadline":    time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"status":      "pending",
	}
	b, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	w := httptest.NewRecorder()

	handler := CreateTaskHandler(svc)
	handler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201 got %d", resp.StatusCode)
	}
}

func TestPostTaskHandler_Validation(t *testing.T) {
	store := persistence.NewStore()
	svc := services.NewTaskService(store)

	// title too short
	reqBody := map[string]interface{}{
		"title":    "ab",
		"deadline": time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"status":   "pending",
	}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	w := httptest.NewRecorder()
	CreateTaskHandler(svc)(w, req)
	if w.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for short title, got %d", w.Result().StatusCode)
	}

	// invalid status
	reqBody = map[string]interface{}{
		"title":    "Título ok",
		"deadline": time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"status":   "invalid",
	}
	b, _ = json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	w = httptest.NewRecorder()
	CreateTaskHandler(svc)(w, req)
	if w.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", w.Result().StatusCode)
	}

	// past deadline
	reqBody = map[string]interface{}{
		"title":    "Título ok",
		"deadline": time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
		"status":   "pending",
	}
	b, _ = json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	w = httptest.NewRecorder()
	CreateTaskHandler(svc)(w, req)
	if w.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for past deadline, got %d", w.Result().StatusCode)
	}
}
