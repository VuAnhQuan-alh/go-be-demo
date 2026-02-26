package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/johnathan/backend-demo/internal/store"
)

func TestHealthEndpoint(t *testing.T) {
	h := New(store.New())
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp := httptest.NewRecorder()

	h.Routes().ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to parse body: %v", err)
	}

	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", body["status"])
	}
}

func TestTodoLifecycle(t *testing.T) {
	h := New(store.New())
	router := h.Routes()

	payload := map[string]string{"title": "write docs"}
	buf, _ := json.Marshal(payload)
	postReq := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewReader(buf))
	postResp := httptest.NewRecorder()
	router.ServeHTTP(postResp, postReq)

	if postResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", postResp.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/todos", nil)
	getResp := httptest.NewRecorder()
	router.ServeHTTP(getResp, getReq)

	if getResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getResp.Code)
	}

	var todos []store.Todo
	if err := json.NewDecoder(getResp.Body).Decode(&todos); err != nil {
		t.Fatalf("failed to parse todos: %v", err)
	}

	if len(todos) != 1 || todos[0].Title != "write docs" {
		t.Fatalf("unexpected todos slice: %+v", todos)
	}
}
