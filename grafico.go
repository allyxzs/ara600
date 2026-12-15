package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha o diagrama de vias do workflow da demo: estações
// por nível, trilhos ligando dependências, caminho crítico em vermelho
// de sinal. Determinístico byte a byte (sem relógio, sem aleatório).
func graficoSVG() string {
	_, a, sim := demoAnalise()
	const (
		largura = 960
		altura  = 460
		margemX = 70
		topoY   = 96
		caixaL  = 118
		caixaA  = 54
	)
	porID := map[string]NoAnalisado{}
	for _, n := range a.Nos {
		porID[n.ID] = n
	}
	// Posição de cada estação: coluna = nível, linha = ordem no nível.
	pos := map[string][2]float64{}
	passoX := float64(largura-2*margemX-caixaL) / float64(maxInt(a.TotalNiveis-1, 1))
	for i, nivel := range a.Niveis {
		for j, id := range nivel {
			x := float64(margemX) + float64(i)*passoX
			y := float64(topoY) + float64(j)*118
			if len(nivel) == 1 {
				y = float64(topoY) + 59
			}
			pos[id] = [2]float64{x, y}
		}
	}
	critico := map[string]bool{}
	for _, id := range a.CaminhoCritico {
		critico[id] = true
	}
	arestaCritica := map[string]bool{}
	for i := 1; i < len(a.CaminhoCritico); i++ {
		arestaCritica[a.CaminhoCritico[i-1]+"→"+a.CaminhoCritico[i]] = true
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Diagrama de vias do workflow %s">`+"\n",
		largura, altura, largura, altura, html.EscapeString(a.Nome))
	b.WriteString(`<rect width="960" height="460" fill="#17211c"/>` + "\n")
	b.WriteString(`<rect x="14" y="14" width="932" height="432" rx="14" fill="none" stroke="#c9a227" stroke-width="2"/>` + "\n")
	fmt.Fprintf(&b, `<text x="480" y="44" text-anchor="middle" font-family="Georgia,serif" font-size="24" fill="#f2e7c9">ARA 600 — %s</text>`+"\n", html.EscapeString(a.Nome))
	fmt.Fprintf(&b, `<text x="480" y="68" text-anchor="middle" font-family="monospace" font-size="13" fill="#b9c4b4">%d estações · %d níveis · caminho crítico %s (vermelho) · simulação %s com %d retries</text>`+"\n",
		a.TotalNos, a.TotalNiveis, formatarSegundos(a.DuracaoCaminhoCriticoSeg),
		formatarSegundos(sim.DuracaoTotalSeg), sim.TotalRetries)

	// Trilhos primeiro (atrás das estações): linha dupla + dormentes.
	for _, n := range a.Nos {
		for _, dep := range n.DependeDe {
			p1, p2 := pos[dep], pos[n.ID]
			x1, y1 := p1[0]+caixaL, p1[1]+caixaA/2
			x2, y2 := p2[0], p2[1]+caixaA/2
			cor, larguraTraco := "#8fa393", 2
			if arestaCritica[dep+"→"+n.ID] {
				cor, larguraTraco = "#d64541", 4
			}
			fmt.Fprintf(&b, `<path d="M %.0f %.0f C %.0f %.0f, %.0f %.0f, %.0f %.0f" fill="none" stroke="%s" stroke-width="%d"/>`+"\n",
				x1, y1, x1+34, y1, x2-34, y2, x2, y2, cor, larguraTraco)
			fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="4" fill="%s"/>`+"\n", x2, y2, cor)
		}
	}
	// Estações.
	for _, n := range a.Nos {
		p := pos[n.ID]
		borda, fundo := "#c9a227", "#22352a"
		if critico[n.ID] {
			borda, fundo = "#d64541", "#3a2723"
		}
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%d" height="%d" rx="8" fill="%s" stroke="%s" stroke-width="2"/>`+"\n",
			p[0], p[1], caixaL, caixaA, fundo, borda)
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="6" fill="#57c46a" stroke="#0e1511" stroke-width="2"/>`+"\n",
			p[0]+14, p[1]+16)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="11" font-weight="bold" fill="#f2e7c9">%s</text>`+"\n",
			p[0]+26, p[1]+20, html.EscapeString(n.ID))
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="11" fill="#b9c4b4">%s.%s · %s</text>`+"\n",
			p[0]+10, p[1]+40, html.EscapeString(n.Servico), html.EscapeString(n.Acao),
			formatarSegundos(n.DuracaoSegundos))
	}
	fmt.Fprintf(&b, `<text x="480" y="428" text-anchor="middle" font-family="monospace" font-size="12" fill="#8fa393">ordem: %s</text>`+"\n",
		html.EscapeString(strings.Join(a.OrdemTopologica, " → ")))
	b.WriteString("</svg>\n")
	return b.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
