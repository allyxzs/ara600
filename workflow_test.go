package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func deveAnalisar(t *testing.T, js string) (*Workflow, *Analise) {
	t.Helper()
	wf, a, err := analisarWorkflow([]byte(js))
	if err != nil {
		t.Fatalf("esperava workflow válido, erro: %v", err)
	}
	return wf, a
}

func deveFalhar(t *testing.T, js, trecho string) {
	t.Helper()
	_, _, err := analisarWorkflow([]byte(js))
	if err == nil {
		t.Fatalf("esperava erro contendo %q, veio sucesso", trecho)
	}
	if !strings.Contains(err.Error(), trecho) {
		t.Fatalf("erro %q não contém %q", err.Error(), trecho)
	}
}

func TestDemoValoresFixos(t *testing.T) {
	_, a, sim := demoAnalise()
	if a.TotalNos != 8 || a.TotalArestas != 9 || a.TotalNiveis != 6 || a.ParalelismoMaximo != 2 {
		t.Fatalf("demo: nós=%d arestas=%d níveis=%d paralelismo=%d", a.TotalNos, a.TotalArestas, a.TotalNiveis, a.ParalelismoMaximo)
	}
	if a.DuracaoCaminhoCriticoSeg != 21 || a.DuracaoSequencialSeg != 26 || a.GanhoParalelismo != 1.24 {
		t.Fatalf("demo: crítico=%v sequencial=%v ganho=%v", a.DuracaoCaminhoCriticoSeg, a.DuracaoSequencialSeg, a.GanhoParalelismo)
	}
	esperado := "coletar-pedidos → conferir-pagamentos → emitir-faturas → enviar-emails → avisar-equipe → arquivar"
	if got := strings.Join(a.CaminhoCritico, " → "); got != esperado {
		t.Fatalf("caminho crítico = %q", got)
	}
	if !sim.Sucesso || sim.DuracaoTotalSeg != 30 || sim.TotalTentativas != 10 || sim.TotalRetries != 2 || sim.NosOk != 8 {
		t.Fatalf("simulação demo: %+v", sim)
	}
	if sim.Modo != "simulacao-local" || !strings.Contains(sim.Rotulo, "nenhuma conexão real") {
		t.Fatalf("simulação sem rótulo honesto: %+v", sim)
	}
}

func TestDemoTextoDeterministicoEMascarado(t *testing.T) {
	um, dois := rodarDemo(), rodarDemo()
	if um != dois {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"8 nós", "6 níveis", "caminho crítico", "••••1234", "••••9876", "duração total 30s"} {
		if !strings.Contains(strings.ToLower(um), strings.ToLower(trecho)) {
			t.Fatalf("demo sem %q:\n%s", trecho, um)
		}
	}
	if strings.Contains(um, "defina-no-seu-ambiente") {
		t.Fatal("demo vazou valor de parâmetro secreto")
	}
}

func TestOrdemTopologicaENiveis(t *testing.T) {
	_, a := deveAnalisar(t, `{"nome":"x","nos":[
		{"id":"c","servico":"s","acao":"a","depende_de":["a","b"],"duracao_segundos":1},
		{"id":"b","servico":"s","acao":"a","duracao_segundos":5},
		{"id":"a","servico":"s","acao":"a","duracao_segundos":2}]}`)
	// Prontos iniciais na ordem declarada: b antes de a.
	if got := strings.Join(a.OrdemTopologica, ","); got != "b,a,c" {
		t.Fatalf("ordem = %s", got)
	}
	if a.TotalNiveis != 2 || len(a.Niveis[0]) != 2 || a.ParalelismoMaximo != 2 {
		t.Fatalf("níveis = %v", a.Niveis)
	}
	if got := strings.Join(a.CaminhoCritico, ","); got != "b,c" || a.DuracaoCaminhoCriticoSeg != 6 {
		t.Fatalf("crítico = %s (%v)", got, a.DuracaoCaminhoCriticoSeg)
	}
}

func TestCicloDetectadoComCaminho(t *testing.T) {
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","depende_de":["c"],"duracao_segundos":1},
		{"id":"b","servico":"s","acao":"a","depende_de":["a"],"duracao_segundos":1},
		{"id":"c","servico":"s","acao":"a","depende_de":["b"],"duracao_segundos":1}]}`,
		"ciclo de dependências")
}

func TestValidacoes(t *testing.T) {
	deveFalhar(t, `{"nome":"x","nos":[]}`, "sem nós")
	deveFalhar(t, `{"nos":[{"id":"a","servico":"s","acao":"a","duracao_segundos":1}]}`, "sem \"nome\"")
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":1},
		{"id":"a","servico":"s","acao":"a","duracao_segundos":1}]}`, "duplicado")
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","depende_de":["fantasma"],"duracao_segundos":1}]}`,
		"não existe")
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":1},
		{"id":"b","servico":"s","acao":"a","depende_de":["a","a"],"duracao_segundos":1}]}`,
		"duas vezes")
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","depende_de":["a"],"duracao_segundos":1}]}`,
		"si mesmo")
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"A Maiúscula","servico":"s","acao":"a","duracao_segundos":1}]}`, "id de nó inválido")
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":1,"tentativas":99}]}`, "tentativas fora")
	deveFalhar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":-1}]}`, "duracao_segundos fora")
	deveFalhar(t, `{"nome":"x","campo_extra":1,"nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":1}]}`, "JSON inválido")
	deveFalhar(t, `não é json`, "JSON inválido")
}

func TestMascaraDeSegredos(t *testing.T) {
	_, a := deveAnalisar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":1,"parametros":{
			"token":"segredo-total-4321","limite":10,
			"aninhado":{"senha":"abc12345","visivel":"sim"}}}]}`)
	saida, _ := json.Marshal(a)
	if strings.Contains(string(saida), "segredo-total") || strings.Contains(string(saida), "abc12345") {
		t.Fatalf("análise vazou segredo: %s", saida)
	}
	if !strings.Contains(string(saida), "••••4321") || !strings.Contains(string(saida), "••••2345") {
		t.Fatalf("máscara inesperada: %s", saida)
	}
	if mascararValor("curto") != "••••rto" && mascararValor("abc") != "••••" {
		t.Fatal("máscara de valor curto errada")
	}
}

func TestSimulacaoRetryEFalhaBloqueiaDependentes(t *testing.T) {
	wf, a := deveAnalisar(t, `{"nome":"x","nos":[
		{"id":"a","servico":"s","acao":"a","duracao_segundos":2,"tentativas":2,"falhas_simuladas":5},
		{"id":"b","servico":"s","acao":"a","depende_de":["a"],"duracao_segundos":1},
		{"id":"c","servico":"s","acao":"a","duracao_segundos":3,"tentativas":3,"falhas_simuladas":2}]}`)
	sim := simular(wf, a)
	if sim.Sucesso || sim.NosFalha != 1 || sim.NosBloqueados != 1 || sim.NosOk != 1 {
		t.Fatalf("sim = %+v", sim)
	}
	// a: 2 tentativas × 2s = falha em t=4; c: 3 tentativas × 3s = ok em t=9.
	if sim.DuracaoTotalSeg != 9 || sim.TotalTentativas != 5 || sim.TotalRetries != 3 {
		t.Fatalf("tempos/tentativas: %+v", sim)
	}
	estados := map[string]string{}
	for _, r := range sim.Resultados {
		estados[r.ID] = r.Estado
	}
	if estados["a"] != "falha" || estados["b"] != "bloqueado" || estados["c"] != "ok" {
		t.Fatalf("estados = %v", estados)
	}
	// Eventos cronológicos.
	for i := 1; i < len(sim.Eventos); i++ {
		if sim.Eventos[i].TempoSeg < sim.Eventos[i-1].TempoSeg {
			t.Fatalf("eventos fora de ordem: %v", sim.Eventos)
		}
	}
}

func TestNoHTTPSemRedeEhSimulado(t *testing.T) {
	// Sem --permitir-rede, nó http não toca a rede: URL inalcançável
	// mesmo assim "conclui" na simulação, rotulada como tal.
	wf, a := deveAnalisar(t, `{"nome":"x","nos":[
		{"id":"chamar","servico":"http","acao":"GET","duracao_segundos":1,
		 "parametros":{"url":"https://exemplo.invalid/nao-chamar"}}]}`)
	sim := simular(wf, a)
	if !sim.Sucesso || sim.Modo != "simulacao-local" {
		t.Fatalf("sim http sem rede = %+v", sim)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	um, dois := graficoSVG(), graficoSVG()
	if um != dois {
		t.Fatal("grafico não é byte a byte determinístico")
	}
	for _, trecho := range []string{"<svg", "coletar-pedidos", "caminho crítico 21s", "#d64541"} {
		if !strings.Contains(um, trecho) {
			t.Fatalf("grafico sem %q", trecho)
		}
	}
}
