package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara696" || corpo["porta"] != float64(6960) {
		t.Fatalf("health errado: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Dona Cida") {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
}

func TestPaginaBolo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	corpo := rec.Body.String()
	if !strings.Contains(corpo, "vela") || !strings.Contains(corpo, "nada é enviado") {
		t.Fatal("página sem bolo/velas ou sem o aviso")
	}
}

func TestPostAgenda(t *testing.T) {
	entrada := `{"dados":{"contatos":[{"nome":"Ana","aniversario":"12-16","relacao":"amiga"}],"encontros":[]}}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/agenda", strings.NewReader(entrada))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ana") {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
}
