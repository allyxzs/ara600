package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// A demo roda o workflow fictício de exemplo/workflow-exemplo.json,
// embutido no binário: mesmos valores em qualquer máquina, offline.

//go:embed exemplo/workflow-exemplo.json
var workflowExemplo []byte

func demoAnalise() (*Workflow, *Analise, *Simulacao) {
	wf, analise, err := analisarWorkflow(workflowExemplo)
	if err != nil {
		panic("workflow de exemplo inválido: " + err.Error())
	}
	return wf, analise, simular(wf, analise)
}

func rodarDemo() string {
	_, a, sim := demoAnalise()
	var b strings.Builder
	b.WriteString("ARA 600 — Orquestrador · mesa de manobra\n")
	fmt.Fprintf(&b, "Workflow: %s (exemplo fictício, %s)\n\n", a.Nome, rotuloSimulacao)
	fmt.Fprintf(&b, "Estações: %d nós · %d trilhos (dependências) · %d níveis · paralelismo máximo %d\n",
		a.TotalNos, a.TotalArestas, a.TotalNiveis, a.ParalelismoMaximo)
	for i, nivel := range a.Niveis {
		fmt.Fprintf(&b, "  nível %d: %s\n", i+1, strings.Join(nivel, " ∥ "))
	}
	fmt.Fprintf(&b, "\nOrdem topológica: %s\n", strings.Join(a.OrdemTopologica, " → "))
	fmt.Fprintf(&b, "Caminho crítico: %s = %s\n",
		strings.Join(a.CaminhoCritico, " → "), formatarSegundos(a.DuracaoCaminhoCriticoSeg))
	fmt.Fprintf(&b, "Se fosse tudo em fila única: %s · ganho do paralelismo: %sx\n",
		formatarSegundos(a.DuracaoSequencialSeg),
		strings.Replace(fmt.Sprintf("%.2f", a.GanhoParalelismo), ".", ",", 1))
	b.WriteString("\nParâmetros (segredos sempre mascarados):\n")
	for _, n := range a.Nos {
		if len(n.ParametrosMascarados) == 0 {
			continue
		}
		chaves := chavesOrdenadas(n.ParametrosMascarados)
		partes := []string{}
		for _, c := range chaves {
			partes = append(partes, fmt.Sprintf("%s=%v", c, n.ParametrosMascarados[c]))
		}
		fmt.Fprintf(&b, "  %s (%s.%s): %s\n", n.ID, n.Servico, n.Acao, strings.Join(partes, ", "))
	}
	b.WriteString("\nLivro de manobras (tempo virtual da simulação):\n")
	for _, ev := range sim.Eventos {
		fmt.Fprintf(&b, "  t=%-4s %-22s %-16s %s\n",
			formatarSegundos(ev.TempoSeg), ev.No, ev.Tipo, ev.Detalhe)
	}
	fmt.Fprintf(&b, "\nResultado: %d ok · %d falha · %d bloqueado · %d tentativas (%d retries) · duração total %s\n",
		sim.NosOk, sim.NosFalha, sim.NosBloqueados, sim.TotalTentativas,
		sim.TotalRetries, formatarSegundos(sim.DuracaoTotalSeg))
	b.WriteString("Nenhuma conexão real foi feita: é o ensaio na mesa, antes de puxar a alavanca de verdade.\n")
	return b.String()
}

func chavesOrdenadas(m map[string]any) []string {
	chaves := make([]string, 0, len(m))
	for c := range m {
		chaves = append(chaves, c)
	}
	for i := 1; i < len(chaves); i++ {
		for j := i; j > 0 && chaves[j] < chaves[j-1]; j-- {
			chaves[j], chaves[j-1] = chaves[j-1], chaves[j]
		}
	}
	return chaves
}
