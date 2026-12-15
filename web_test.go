package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ara541"`) {
		t.Errorf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var resp respostaComparar
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Grupos) != 6 || resp.Cesta == nil || resp.Cesta.MelhorLoja != "Mercado Lua" {
		t.Errorf("demo API inesperada: %+v", resp.Cesta)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "OFERTA DE VERDADE") {
		t.Errorf("UI etiqueta não servida: %d", rec.Code)
	}
}

func TestCompararPOST(t *testing.T) {
	mux := novoMux()
	corpo := `{"ofertas":[{"produto":"Arroz","loja":"A","preco":10,"quantidade":2,"unidade":"kg"},{"produto":"Arroz","loja":"B","preco":6,"quantidade":1,"unidade":"kg"}],"cesta":[{"produto":"Arroz","quantidade":5}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/comparar", strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rec, req)
	var resp respostaComparar
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Grupos[0].MelhorLoja != "A" || resp.Cesta.MixTotal != 25 {
		t.Errorf("POST comparar inesperado: %+v", resp)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/comparar", strings.NewReader(`{"ofertas":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("ofertas vazias deveriam dar 400, got %d", rec.Code)
	}
}
