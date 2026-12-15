package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, rota, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestPaginaMesaDeManobra(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{
		"ARA 600", "mesa de manobra", "banco", "alavanca", "coletar-pedidos",
		"arquivar", "••••1234", "/api/executar", "simulação",
	} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "defina-no-seu-ambiente") {
		t.Fatal("página vazou valor de parâmetro secreto")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("sem Cache-Control: no-store")
	}
}

func TestAPIHealthEDemo(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status": "ok"`) &&
		!strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
	rec = requisitar(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("demo = %d", rec.Code)
	}
	var resp struct {
		Analise   Analise   `json:"analise"`
		Simulacao Simulacao `json:"simulacao"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Analise.TotalNos != 8 || resp.Simulacao.DuracaoTotalSeg != 30 || !resp.Simulacao.Sucesso {
		t.Fatalf("demo API = %+v / %+v", resp.Analise, resp.Simulacao)
	}
}

func TestAPIValidarEExecutar(t *testing.T) {
	js := `{"nome":"mini","nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":2,"parametros":{"token":"xyz-7777"}},
		{"id":"b","servico":"s","acao":"a","depende_de":["a"],"duracao_segundos":3}]}`
	rec := requisitar(t, http.MethodPost, "/api/validar", js)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "xyz-7777") {
		t.Fatalf("validar = %d %s", rec.Code, rec.Body.String())
	}
	rec = requisitar(t, http.MethodPost, "/api/executar", js)
	if rec.Code != http.StatusOK {
		t.Fatalf("executar = %d %s", rec.Code, rec.Body.String())
	}
	var sim Simulacao
	if err := json.Unmarshal(rec.Body.Bytes(), &sim); err != nil {
		t.Fatal(err)
	}
	if !sim.Sucesso || sim.DuracaoTotalSeg != 5 || sim.Modo != "simulacao-local" {
		t.Fatalf("sim API = %+v", sim)
	}
}

func TestAPIErros(t *testing.T) {
	if rec := requisitar(t, http.MethodPost, "/api/validar", `{"nome":"x","nos":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("validar inválido = %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodGet, "/api/validar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET validar = %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodGet, "/rota-que-nao-existe", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida = %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodPost, "/", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST / = %d", rec.Code)
	}
}
