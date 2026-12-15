package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Servidor da mesa de manobra: só 127.0.0.1, sem log de acesso, corpo
// limitado, Cache-Control: no-store. A API web NUNCA acessa rede
// externa — validar/executar aqui são sempre simulação local, mesmo
// para nós http (rede real só pela CLI com --permitir-rede).

const maxCorpo = 1 << 20 // 1 MiB

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/validar", apiValidar)
	mux.HandleFunc("/api/executar", apiExecutar)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 600 — mesa de manobra acesa em http://127.0.0.1:%d (só nesta máquina; Ctrl+C desliga os sinais)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func metodo(w http.ResponseWriter, r *http.Request, permitido string) bool {
	if r.Method == permitido {
		return true
	}
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "use "+permitido+" nesta rota")
	return false
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta mesa de manobra")
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML()))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "agente": "ARA 600 — Orquestrador",
		"versao": versao, "rede_externa": false,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	_, analise, sim := demoAnalise()
	escreverJSON(w, http.StatusOK, map[string]any{
		"analise": analise, "simulacao": sim,
	})
}

// lerWorkflowDoCorpo lê e valida o JSON postado (sem rede, sempre).
func lerWorkflowDoCorpo(w http.ResponseWriter, r *http.Request) (*Workflow, *Analise, bool) {
	dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo+1))
	if err != nil || len(dados) > maxCorpo {
		erroJSON(w, http.StatusBadRequest, "corpo inválido ou maior que 1 MiB")
		return nil, nil, false
	}
	wf, analise, err := analisarWorkflow(dados)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return nil, nil, false
	}
	return wf, analise, true
}

func apiValidar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	_, analise, ok := lerWorkflowDoCorpo(w, r)
	if !ok {
		return
	}
	escreverJSON(w, http.StatusOK, analise)
}

func apiExecutar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	wf, analise, ok := lerWorkflowDoCorpo(w, r)
	if !ok {
		return
	}
	// permitirRede=false sempre aqui: a web só ensaia na mesa.
	escreverJSON(w, http.StatusOK, simular(wf, analise))
}
