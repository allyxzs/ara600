package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 600 — Orquestrador
A mesa de manobra dos seus workflows: trilhos entre serviços, alavancas com retry.

Uso:
  ara600 demo                          ensaio determinístico offline (workflow de exemplo)
  ara600 validar <arquivo.json>        valida e planeja: ordem, níveis, caminho crítico
  ara600 executar <arquivo.json>       simulação local determinística (sem rede)
  ara600 executar <arquivo.json> --permitir-rede
                                       nós servico="http" chamam de verdade a
                                       parametros.url declarada no workflow;
                                       os demais seguem simulados
  ara600 serve [porta]                 mesa de manobra web em http://127.0.0.1:6000
  ara600 grafico [arquivo]             diagrama de vias SVG da demo
                                       (padrão: assets/grafico.svg)
  ara600 versao                        mostra a versão
  ara600 help                          esta ajuda

Segredos: parâmetros como token/senha/chave_api aparecem sempre mascarados
(••••1234) na saída, na UI e nos logs. Rede externa nunca é acessada sem
--permitir-rede explícito e URL declarada por você no workflow.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 600 Orquestrador %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "validar":
		if err := comandoArquivo(args[1:], false); err != nil {
			falhar(err)
		}
	case "executar":
		if err := comandoArquivo(args[1:], true); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6000
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

// comandoArquivo implementa validar/executar sobre um JSON do usuário.
func comandoArquivo(args []string, executarCmd bool) error {
	permitirRede := false
	arquivo := ""
	for _, a := range args {
		switch {
		case a == "--permitir-rede":
			if !executarCmd {
				return fmt.Errorf("--permitir-rede só vale para o comando executar")
			}
			permitirRede = true
		case strings.HasPrefix(a, "--"):
			return fmt.Errorf("opção desconhecida: %s", a)
		case arquivo == "":
			arquivo = a
		default:
			return fmt.Errorf("argumento extra inesperado: %s", a)
		}
	}
	if arquivo == "" {
		return fmt.Errorf("informe o arquivo do workflow (ex.: exemplo/workflow-exemplo.json)")
	}
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return err
	}
	wf, analise, err := analisarWorkflow(dados)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if !executarCmd {
		return enc.Encode(analise)
	}
	sim := executar(wf, analise, permitirRede)
	if err := enc.Encode(sim); err != nil {
		return err
	}
	if !sim.Sucesso {
		os.Exit(3) // workflow rodou, mas nem todas as estações concluíram
	}
	return nil
}
