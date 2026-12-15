package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Núcleo do ARA 600 — Orquestrador.
//
// Um workflow é um JSON com nós (estações-serviço) ligados por
// dependências (trilhos). Este arquivo valida o desenho: ids únicos,
// dependências conhecidas e sem repetição, ausência de ciclos, ordem
// topológica determinística, níveis de paralelismo e caminho crítico.
//
// Nada aqui toca a rede. A execução padrão é uma simulação local
// determinística (ver simulacao.go); rede real só com --permitir-rede
// explícito na CLI, para nós HTTP com URL declarada pelo usuário.

const (
	maxNos         = 200
	maxTentativas  = 10
	maxDuracaoSeg  = 86400
	maxFalhasSimul = 100
	versaoFormato  = 1
)

var idValido = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// No é uma estação do workflow: um serviço + ação, com dependências.
type No struct {
	ID              string         `json:"id"`
	Servico         string         `json:"servico"`
	Acao            string         `json:"acao"`
	DependeDe       []string       `json:"depende_de,omitempty"`
	DuracaoSegundos float64        `json:"duracao_segundos"`
	Tentativas      int            `json:"tentativas,omitempty"` // 0 no JSON = 1
	FalhasSimuladas int            `json:"falhas_simuladas,omitempty"`
	Parametros      map[string]any `json:"parametros,omitempty"`
}

// Workflow é o documento JSON de entrada.
type Workflow struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao,omitempty"`
	Nos       []No   `json:"nos"`
}

// NoAnalisado é a visão segura de um nó: parâmetros já mascarados.
type NoAnalisado struct {
	ID                   string         `json:"id"`
	Servico              string         `json:"servico"`
	Acao                 string         `json:"acao"`
	DependeDe            []string       `json:"depende_de"`
	Nivel                int            `json:"nivel"` // 1 = primeira leva
	DuracaoSegundos      float64        `json:"duracao_segundos"`
	Tentativas           int            `json:"tentativas"`
	FalhasSimuladas      int            `json:"falhas_simuladas"`
	ParametrosMascarados map[string]any `json:"parametros_mascarados,omitempty"`
	NoCaminhoCritico     bool           `json:"no_caminho_critico"`
}

// Analise é o resultado da validação + planejamento do workflow.
type Analise struct {
	Nome                     string        `json:"nome"`
	Descricao                string        `json:"descricao,omitempty"`
	TotalNos                 int           `json:"total_nos"`
	TotalArestas             int           `json:"total_arestas"`
	OrdemTopologica          []string      `json:"ordem_topologica"`
	Niveis                   [][]string    `json:"niveis"`
	TotalNiveis              int           `json:"total_niveis"`
	ParalelismoMaximo        int           `json:"paralelismo_maximo"`
	CaminhoCritico           []string      `json:"caminho_critico"`
	DuracaoCaminhoCriticoSeg float64       `json:"duracao_caminho_critico_segundos"`
	DuracaoSequencialSeg     float64       `json:"duracao_sequencial_segundos"`
	GanhoParalelismo         float64       `json:"ganho_paralelismo"` // sequencial / caminho crítico
	Nos                      []NoAnalisado `json:"nos"`
}

// analisarWorkflow faz parse + validação + planejamento. Erros são
// mensagens em pt-BR prontas para CLI/API, sem ecoar segredos.
func analisarWorkflow(dados []byte) (*Workflow, *Analise, error) {
	wf, err := parseWorkflow(dados)
	if err != nil {
		return nil, nil, err
	}
	analise, err := planejar(wf)
	if err != nil {
		return nil, nil, err
	}
	return wf, analise, nil
}

func parseWorkflow(dados []byte) (*Workflow, error) {
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	var wf Workflow
	if err := dec.Decode(&wf); err != nil {
		return nil, fmt.Errorf("JSON inválido: %v", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("JSON inválido: conteúdo extra depois do documento")
	}
	if err := validarEstrutura(&wf); err != nil {
		return nil, err
	}
	return &wf, nil
}

func validarEstrutura(wf *Workflow) error {
	if strings.TrimSpace(wf.Nome) == "" {
		return fmt.Errorf("workflow sem \"nome\"")
	}
	if len(wf.Nos) == 0 {
		return fmt.Errorf("workflow %q sem nós: declare ao menos um nó em \"nos\"", wf.Nome)
	}
	if len(wf.Nos) > maxNos {
		return fmt.Errorf("workflow com %d nós excede o limite de %d", len(wf.Nos), maxNos)
	}
	ids := map[string]bool{}
	for i := range wf.Nos {
		n := &wf.Nos[i]
		if !idValido.MatchString(n.ID) {
			return fmt.Errorf("id de nó inválido %q: use minúsculas, dígitos, \"-\" ou \"_\", começando por letra ou dígito", n.ID)
		}
		if ids[n.ID] {
			return fmt.Errorf("id de nó duplicado: %q", n.ID)
		}
		ids[n.ID] = true
		if strings.TrimSpace(n.Servico) == "" {
			return fmt.Errorf("nó %q sem \"servico\"", n.ID)
		}
		if strings.TrimSpace(n.Acao) == "" {
			return fmt.Errorf("nó %q sem \"acao\"", n.ID)
		}
		if n.DuracaoSegundos < 0 || n.DuracaoSegundos > maxDuracaoSeg {
			return fmt.Errorf("nó %q com duracao_segundos fora de 0–%d: %v", n.ID, maxDuracaoSeg, n.DuracaoSegundos)
		}
		if n.Tentativas == 0 {
			n.Tentativas = 1
		}
		if n.Tentativas < 1 || n.Tentativas > maxTentativas {
			return fmt.Errorf("nó %q com tentativas fora de 1–%d: %d", n.ID, maxTentativas, n.Tentativas)
		}
		if n.FalhasSimuladas < 0 || n.FalhasSimuladas > maxFalhasSimul {
			return fmt.Errorf("nó %q com falhas_simuladas fora de 0–%d: %d", n.ID, maxFalhasSimul, n.FalhasSimuladas)
		}
		vistos := map[string]bool{}
		for _, dep := range n.DependeDe {
			if dep == n.ID {
				return fmt.Errorf("nó %q depende de si mesmo", n.ID)
			}
			if vistos[dep] {
				return fmt.Errorf("nó %q lista a dependência %q duas vezes", n.ID, dep)
			}
			vistos[dep] = true
		}
	}
	for _, n := range wf.Nos {
		for _, dep := range n.DependeDe {
			if !ids[dep] {
				return fmt.Errorf("nó %q depende de %q, que não existe no workflow", n.ID, dep)
			}
		}
	}
	return nil
}

// planejar calcula ordem topológica (Kahn estável pela ordem declarada),
// níveis, caminho crítico e estatísticas. Ciclo vira erro com o caminho.
func planejar(wf *Workflow) (*Analise, error) {
	indice := map[string]int{}
	for i, n := range wf.Nos {
		indice[n.ID] = i
	}
	dependentes := map[string][]string{}
	grau := map[string]int{}
	arestas := 0
	for _, n := range wf.Nos {
		grau[n.ID] = len(n.DependeDe)
		arestas += len(n.DependeDe)
		for _, dep := range n.DependeDe {
			dependentes[dep] = append(dependentes[dep], n.ID)
		}
	}
	// Kahn determinístico: entre os prontos, sempre o declarado primeiro.
	prontos := []string{}
	for _, n := range wf.Nos {
		if grau[n.ID] == 0 {
			prontos = append(prontos, n.ID)
		}
	}
	ordem := []string{}
	for len(prontos) > 0 {
		sort.Slice(prontos, func(a, b int) bool { return indice[prontos[a]] < indice[prontos[b]] })
		id := prontos[0]
		prontos = prontos[1:]
		ordem = append(ordem, id)
		for _, dep := range dependentes[id] {
			grau[dep]--
			if grau[dep] == 0 {
				prontos = append(prontos, dep)
			}
		}
	}
	if len(ordem) != len(wf.Nos) {
		return nil, fmt.Errorf("ciclo de dependências detectado: %s", strings.Join(caminhoDoCiclo(wf, grau), " → "))
	}

	// Níveis: 1 + maior nível das dependências.
	nivel := map[string]int{}
	// Caminho crítico: maior soma de durações até o nó (DP na ordem topo).
	melhorAte := map[string]float64{}
	anterior := map[string]string{}
	for _, id := range ordem {
		n := wf.Nos[indice[id]]
		nv, melhor, ant := 1, n.DuracaoSegundos, ""
		for _, dep := range n.DependeDe {
			if nivel[dep]+1 > nv {
				nv = nivel[dep] + 1
			}
			if cand := melhorAte[dep] + n.DuracaoSegundos; cand > melhor {
				melhor, ant = cand, dep
			}
		}
		nivel[id], melhorAte[id], anterior[id] = nv, melhor, ant
	}
	totalNiveis := 0
	for _, nv := range nivel {
		if nv > totalNiveis {
			totalNiveis = nv
		}
	}
	niveis := make([][]string, totalNiveis)
	for i := range niveis {
		niveis[i] = []string{}
	}
	for _, id := range ordem {
		niveis[nivel[id]-1] = append(niveis[nivel[id]-1], id)
	}
	paralelismo := 0
	for _, grupo := range niveis {
		if len(grupo) > paralelismo {
			paralelismo = len(grupo)
		}
	}
	// Fim do caminho crítico: maior melhorAte (desempate pela ordem topo).
	fimCritico, durCritica := "", -1.0
	for _, id := range ordem {
		if melhorAte[id] > durCritica {
			fimCritico, durCritica = id, melhorAte[id]
		}
	}
	critico := []string{}
	ehCritico := map[string]bool{}
	for id := fimCritico; id != ""; id = anterior[id] {
		critico = append([]string{id}, critico...)
		ehCritico[id] = true
	}
	sequencial := 0.0
	for _, n := range wf.Nos {
		sequencial += n.DuracaoSegundos
	}
	ganho := 1.0
	if durCritica > 0 {
		ganho = sequencial / durCritica
	}

	analise := &Analise{
		Nome: wf.Nome, Descricao: wf.Descricao,
		TotalNos: len(wf.Nos), TotalArestas: arestas,
		OrdemTopologica: ordem, Niveis: niveis, TotalNiveis: totalNiveis,
		ParalelismoMaximo: paralelismo, CaminhoCritico: critico,
		DuracaoCaminhoCriticoSeg: durCritica, DuracaoSequencialSeg: sequencial,
		GanhoParalelismo: arredondar2(ganho),
	}
	for _, id := range ordem {
		n := wf.Nos[indice[id]]
		deps := n.DependeDe
		if deps == nil {
			deps = []string{}
		}
		analise.Nos = append(analise.Nos, NoAnalisado{
			ID: n.ID, Servico: n.Servico, Acao: n.Acao, DependeDe: deps,
			Nivel: nivel[id], DuracaoSegundos: n.DuracaoSegundos,
			Tentativas: n.Tentativas, FalhasSimuladas: n.FalhasSimuladas,
			ParametrosMascarados: mascararParametros(n.Parametros),
			NoCaminhoCritico:     ehCritico[id],
		})
	}
	return analise, nil
}

// caminhoDoCiclo extrai um ciclo concreto entre os nós que o Kahn não
// conseguiu liberar (grau > 0), para a mensagem de erro ser acionável.
func caminhoDoCiclo(wf *Workflow, grau map[string]int) []string {
	porID := map[string]*No{}
	for i := range wf.Nos {
		porID[wf.Nos[i].ID] = &wf.Nos[i]
	}
	inicio := ""
	for _, n := range wf.Nos {
		if grau[n.ID] > 0 {
			inicio = n.ID
			break
		}
	}
	caminho := []string{}
	posicao := map[string]int{}
	atual := inicio
	for {
		if p, ok := posicao[atual]; ok {
			return append(append([]string{}, caminho[p:]...), atual)
		}
		posicao[atual] = len(caminho)
		caminho = append(caminho, atual)
		proximo := ""
		for _, dep := range porID[atual].DependeDe {
			if grau[dep] > 0 {
				proximo = dep
				break
			}
		}
		if proximo == "" {
			return caminho // não deveria acontecer; devolve o parcial
		}
		atual = proximo
	}
}

// --- Máscara de segredos -------------------------------------------------

// chavesSecretas: trechos de nome de parâmetro que indicam segredo.
var chavesSecretas = []string{
	"token", "senha", "password", "secret", "segredo", "chave", "api_key",
	"apikey", "autorizacao", "authorization", "credencial", "credential",
	"private", "privada", "bearer", "cookie", "sessao", "session",
}

func ehChaveSecreta(chave string) bool {
	c := strings.ToLower(chave)
	for _, trecho := range chavesSecretas {
		if strings.Contains(c, trecho) {
			return true
		}
	}
	return false
}

// mascararValor devolve "••••1234" (só os 4 últimos caracteres) ou
// "••••" para valores curtos. Nunca devolve o valor inteiro.
func mascararValor(v any) string {
	s := fmt.Sprintf("%v", v)
	runas := []rune(s)
	if len(runas) <= 4 {
		return "••••"
	}
	return "••••" + string(runas[len(runas)-4:])
}

// mascararParametros copia os parâmetros mascarando os secretos,
// recursivamente em objetos aninhados. É a única forma pela qual
// parâmetros saem do núcleo (UI, API, logs, demo).
func mascararParametros(params map[string]any) map[string]any {
	if len(params) == 0 {
		return nil
	}
	saida := make(map[string]any, len(params))
	for chave, valor := range params {
		if ehChaveSecreta(chave) {
			saida[chave] = mascararValor(valor)
			continue
		}
		if aninhado, ok := valor.(map[string]any); ok {
			saida[chave] = mascararParametros(aninhado)
			continue
		}
		saida[chave] = valor
	}
	return saida
}

func arredondar2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}

// formatarSegundos imprime 21 como "21s" e 2.5 como "2,5s".
func formatarSegundos(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%ds", int64(v))
	}
	return strings.Replace(fmt.Sprintf("%.1fs", v), ".", ",", 1)
}
