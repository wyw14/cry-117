package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wyw14/cry-117/internal/model"
)

func TestHTTPWorkflow(t *testing.T) {
	server, err := buildServer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/healthz", "/api/operations", "/api/line-status", "/api/rescue"} {
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, response.Code, response.Body.String())
		}
	}
	created := httptest.NewRecorder()
	server.Handler().ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/api/operations", bytes.NewBufferString(`{"cabin_id":"cabin-01","station_id":"lower"}`)))
	if created.Code != http.StatusCreated {
		t.Fatalf("create returned %d: %s", created.Code, created.Body.String())
	}
	var operation model.Operation
	if err := json.Unmarshal(created.Body.Bytes(), &operation); err != nil {
		t.Fatal(err)
	}
	boarded := httptest.NewRecorder()
	server.Handler().ServeHTTP(boarded, httptest.NewRequest(http.MethodPost, "/api/operations/"+operation.ID.String()+"/board", nil))
	if boarded.Code != http.StatusOK {
		t.Fatalf("board returned %d: %s", boarded.Code, boarded.Body.String())
	}
	departed := httptest.NewRecorder()
	server.Handler().ServeHTTP(departed, httptest.NewRequest(http.MethodPost, "/api/operations/"+operation.ID.String()+"/depart", bytes.NewBufferString(`{"attempt_id":"workflow-01"}`)))
	if departed.Code != http.StatusOK {
		t.Fatalf("depart returned %d: %s", departed.Code, departed.Body.String())
	}
	rescued := httptest.NewRecorder()
	server.Handler().ServeHTTP(rescued, httptest.NewRequest(http.MethodPost, "/api/rescue", bytes.NewBufferString(`{"operation_id":"`+operation.ID.String()+`"}`)))
	if rescued.Code != http.StatusCreated {
		t.Fatalf("rescue returned %d: %s", rescued.Code, rescued.Body.String())
	}
}
