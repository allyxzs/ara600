# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 600 — Orquestrador (Go, só biblioteca padrão), o
  primeiro agente da família 6xx de Automação & Integrações.
- Workflows visuais em JSON que conectam serviços e agentes: nós com
  serviço, ação, dependências, tentativas/retry, duração e parâmetros.
- Validação completa: ids únicos, dependência desconhecida/duplicada,
  auto-dependência e ciclo (com o caminho do ciclo na mensagem).
- Planejamento determinístico: ordem topológica estável, níveis de
  paralelismo, caminho crítico, duração sequencial e ganho do
  paralelismo.
- Simulação local determinística de execução (pendente → executando →
  ok/falha/bloqueado) com retry e falhas simuladas declaradas no JSON,
  sempre rotulada como simulação — nenhuma conexão fingida.
- Rede real só com `--permitir-rede` explícito na CLI, para nós
  `servico: "http"` com `parametros.url` declarada pelo usuário; demo,
  testes, CI e API web nunca acessam rede externa.
- Segredos (token, senha, chave_api…) sempre mascarados (••••1234) na
  saída, na UI e nos logs.
- Mesa de manobra ferroviária em `127.0.0.1:6000`: quadro de vias com
  estações e trilhos, banco de alavancas clicável, livro de manobras e
  JSON editável chamando `/api/validar` e `/api/executar`; API com
  `/api/health` e `/api/demo`.
- CLI `demo`, `validar`, `executar`, `serve`, `grafico`, `versao` e
  `help`; gráfico SVG (diagrama de vias) gerado pelo próprio código,
  determinístico byte a byte.
