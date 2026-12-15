package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Simulação local determinística de execução.
//
// Máquina de estados por nó: pendente → executando → ok | falha, e
// bloqueado quando alguma dependência falhou. Cada tentativa dura
// duracao_segundos; as primeiras falhas_simuladas tentativas falham
// (declarado no JSON, nunca sorteado). Sem relógio de parede: o tempo
// é virtual, então a mesma entrada produz sempre a mesma saída.
//
// Rede real só existe em executarComRede, chamada apenas pela CLI com
// --permitir-rede explícito, e só para nós com servico "http" e
// parametros.url declarados pelo usuário. Demo, testes, CI e a API web
// nunca chamam essa função.

type Evento struct {
	TempoSeg float64 `json:"tempo_segundos"`
	No       string  `json:"no"`
	Tipo     string  `json:"tipo"` // inicio | tentativa-falhou | ok | falha | bloqueado
	Detalhe  string  `json:"detalhe"`
}

type ResultadoNo struct {
	ID               string  `json:"id"`
	Estado           string  `json:"estado"` // ok | falha | bloqueado
	TentativasUsadas int     `json:"tentativas_usadas"`
	InicioSeg        float64 `json:"inicio_segundos"`
	FimSeg           float64 `json:"fim_segundos"`
}

type Simulacao struct {
	Modo            string        `json:"modo"` // "simulacao-local" | "rede-permitida"
	Rotulo          string        `json:"rotulo"`
	Nome            string        `json:"nome"`
	Sucesso         bool          `json:"sucesso"`
	DuracaoTotalSeg float64       `json:"duracao_total_segundos"`
	TotalTentativas int           `json:"total_tentativas"`
	TotalRetries    int           `json:"total_retries"`
	NosOk           int           `json:"nos_ok"`
	NosFalha        int           `json:"nos_falha"`
	NosBloqueados   int           `json:"nos_bloqueados"`
	Resultados      []ResultadoNo `json:"resultados"`
	Eventos         []Evento      `json:"eventos"`
}

const rotuloSimulacao = "simulação local determinística — nenhuma conexão real foi feita"

// simular executa o workflow em tempo virtual, sem rede.
func simular(wf *Workflow, analise *Analise) *Simulacao {
	return executar(wf, analise, false)
}

// executar é o motor comum. Com permitirRede=false (padrão absoluto),
// nós HTTP são simulados como qualquer outro. Com true — só via CLI
// --permitir-rede — nós servico="http" fazem a requisição de verdade
// (URL do próprio workflow) e a duração vira tempo real medido.
func executar(wf *Workflow, analise *Analise, permitirRede bool) *Simulacao {
	porID := map[string]*No{}
	for i := range wf.Nos {
		porID[wf.Nos[i].ID] = &wf.Nos[i]
	}
	sim := &Simulacao{Nome: wf.Nome, Modo: "simulacao-local", Rotulo: rotuloSimulacao}
	if permitirRede {
		sim.Modo = "rede-permitida"
		sim.Rotulo = "rede permitida pelo usuário (--permitir-rede): nós http chamam a URL declarada; os demais seguem simulados localmente"
	}
	resultado := map[string]*ResultadoNo{}
	for _, id := range analise.OrdemTopologica {
		n := porID[id]
		res := &ResultadoNo{ID: id, Estado: "pendente"}
		resultado[id] = res

		bloqueadoPor := ""
		inicio := 0.0
		for _, dep := range n.DependeDe {
			rd := resultado[dep]
			if rd.Estado != "ok" && bloqueadoPor == "" {
				bloqueadoPor = dep
			}
			if rd.FimSeg > inicio {
				inicio = rd.FimSeg
			}
		}
		if bloqueadoPor != "" {
			res.Estado = "bloqueado"
			res.InicioSeg, res.FimSeg = inicio, inicio
			sim.NosBloqueados++
			sim.Eventos = append(sim.Eventos, Evento{inicio, id, "bloqueado",
				fmt.Sprintf("não partiu: dependência %q não concluiu", bloqueadoPor)})
			continue
		}

		res.InicioSeg = inicio
		sim.Eventos = append(sim.Eventos, Evento{inicio, id, "inicio",
			fmt.Sprintf("%s.%s partiu da estação", n.Servico, n.Acao)})
		tempo := inicio
		sucesso := false
		for tentativa := 1; tentativa <= n.Tentativas; tentativa++ {
			res.TentativasUsadas = tentativa
			sim.TotalTentativas++
			if tentativa > 1 {
				sim.TotalRetries++
			}
			duracao, falhou, detalhe := rodarTentativa(n, tentativa, permitirRede)
			tempo += duracao
			if !falhou {
				sucesso = true
				sim.Eventos = append(sim.Eventos, Evento{tempo, id, "ok",
					fmt.Sprintf("concluiu na tentativa %d/%d%s", tentativa, n.Tentativas, detalhe)})
				break
			}
			if tentativa < n.Tentativas {
				sim.Eventos = append(sim.Eventos, Evento{tempo, id, "tentativa-falhou",
					fmt.Sprintf("tentativa %d/%d falhou%s; alavanca de retry acionada", tentativa, n.Tentativas, detalhe)})
			}
		}
		res.FimSeg = tempo
		if sucesso {
			res.Estado = "ok"
			sim.NosOk++
		} else {
			res.Estado = "falha"
			sim.NosFalha++
			sim.Eventos = append(sim.Eventos, Evento{tempo, id, "falha",
				fmt.Sprintf("esgotou %d tentativa(s); sinal vermelho na estação", n.Tentativas)})
		}
		if tempo > sim.DuracaoTotalSeg {
			sim.DuracaoTotalSeg = tempo
		}
	}
	for _, id := range analise.OrdemTopologica {
		sim.Resultados = append(sim.Resultados, *resultado[id])
	}
	// Eventos em ordem cronológica; desempate estável pela geração.
	sort.SliceStable(sim.Eventos, func(a, b int) bool {
		return sim.Eventos[a].TempoSeg < sim.Eventos[b].TempoSeg
	})
	sim.Sucesso = sim.NosFalha == 0 && sim.NosBloqueados == 0
	return sim
}

// rodarTentativa devolve (duração, falhou, detalhe seguro para log).
// Sem rede: falha se a tentativa está dentro de falhas_simuladas.
func rodarTentativa(n *No, tentativa int, permitirRede bool) (float64, bool, string) {
	if permitirRede && strings.EqualFold(n.Servico, "http") {
		return tentarHTTP(n)
	}
	if tentativa <= n.FalhasSimuladas {
		return n.DuracaoSegundos, true, " (falha simulada declarada no workflow)"
	}
	return n.DuracaoSegundos, false, ""
}

// tentarHTTP é a ÚNICA função com rede do agente. Só é alcançada com
// --permitir-rede na CLI e URL explícita em parametros.url do nó.
// Segredos de parâmetros nunca entram no detalhe devolvido.
func tentarHTTP(n *No) (float64, bool, string) {
	bruta, _ := n.Parametros["url"].(string)
	u, err := url.Parse(strings.TrimSpace(bruta))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return 0, true, " (nó http sem parametros.url http/https válida)"
	}
	if u.User != nil {
		return 0, true, " (URL com credencial embutida recusada; use cabeçalho fora do workflow)"
	}
	metodo := strings.ToUpper(n.Acao)
	if metodo != http.MethodGet && metodo != http.MethodPost {
		metodo = http.MethodGet
	}
	var corpo io.Reader
	if texto, ok := n.Parametros["corpo"].(string); ok && metodo == http.MethodPost {
		corpo = strings.NewReader(texto)
	}
	req, err := http.NewRequest(metodo, u.String(), corpo)
	if err != nil {
		return 0, true, " (requisição inválida)"
	}
	req.Header.Set("User-Agent", "ARA600-Orquestrador/1.0.0")
	cliente := &http.Client{Timeout: 10 * time.Second}
	inicio := time.Now()
	resp, err := cliente.Do(req)
	duracao := time.Since(inicio).Seconds()
	if err != nil {
		return duracao, true, fmt.Sprintf(" (%s %s: erro de rede)", metodo, u.Host)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	detalhe := fmt.Sprintf(" (%s %s → HTTP %d)", metodo, u.Host, resp.StatusCode)
	return duracao, resp.StatusCode >= 400, detalhe
}
