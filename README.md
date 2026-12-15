<p align="center">
  <img src="assets/demo.gif" width="820" alt="Mesa de manobra do ARA 600: a luz do trem percorre o caminho crítico do workflow, acendendo os sinais e puxando as alavancas estação a estação">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Mesa de manobra ferroviária com trilhos ligando estações-serviço e alavancas vermelhas">
</p>

<h1 align="center">ARA 600 — Orquestrador</h1>

<p align="center"><em>A mesa de manobra dos seus workflows: trilhos entre serviços, alavancas com retry.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Quadro de vias com as 8 estações do workflow Publicação da manhã, caminho crítico em vermelho e banco de alavancas">
</p>

O **Orquestrador** desenha, valida e ensaia **workflows visuais que
conectam serviços e agentes** — tudo **na sua máquina**, antes de
qualquer conexão de verdade. Você declara as estações (nós com
serviço, ação, dependências, tentativas e duração) num JSON; ele
confere os trilhos (ciclo? dependência fantasma? id repetido?), calcula
a ordem de partida, os níveis que podem rodar em paralelo, o caminho
crítico e roda uma **simulação local determinística** com retry — o
ensaio completo na mesa, sem fingir que conectou em nada.

É o agente **600**, o primeiro da família ARA **6xx de Automação &
Integrações**: Go só com a biblioteca padrão, sem nuvem, sem conta,
sem telemetria. Rede externa só existe se **você** pedir, com flag
explícita e URL declarada no seu workflow (ver abaixo).

## O ensaio de demonstração

`./bin/ara600 demo` roda o workflow fictício
[`exemplo/workflow-exemplo.json`](exemplo/workflow-exemplo.json)
("Publicação da manhã") e imprime sempre os mesmos valores, em
qualquer máquina ou clone:

| Medida | Valor |
|---|---|
| Estações (nós) | **8** |
| Trilhos (dependências) | **9** |
| Níveis de paralelismo | **6** (paralelismo máximo **2**) |
| Caminho crítico | coletar-pedidos → conferir-pagamentos → emitir-faturas → enviar-emails → avisar-equipe → arquivar = **21s** |
| Se fosse fila única | **26s** (ganho do paralelismo: **1,24x**) |
| Simulação | **8 ok · 0 falha · 0 bloqueado**, 10 tentativas, **2 retries**, duração total **30s** |

Os níveis mostram quem parte junto: `validar-estoque ∥
conferir-pagamentos` no nível 2 e `atualizar-planilha ∥ enviar-emails`
no nível 4. Na simulação, `coletar-pedidos` falha na 1ª tentativa
(falha simulada declarada no JSON) e conclui na 2ª, em t=8s;
`conferir-pagamentos` idem, concluindo em t=18s — por isso o ensaio
leva 30s, e não os 21s do caminho crítico planejado: retry custa
tempo, e a mesa mostra quanto.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Diagrama de vias gerado pelo próprio ARA 600: estações por nível, trilhos de dependência e caminho crítico em vermelho">
</p>

## O formato do workflow

```json
{
  "nome": "Publicação da manhã",
  "nos": [
    {
      "id": "coletar-pedidos",
      "servico": "api-pedidos",
      "acao": "listar",
      "duracao_segundos": 4,
      "tentativas": 3,
      "falhas_simuladas": 1,
      "parametros": { "limite": 50, "token": "defina-no-seu-ambiente-1234" }
    },
    {
      "id": "validar-estoque",
      "servico": "estoque",
      "acao": "conferir",
      "depende_de": ["coletar-pedidos"],
      "duracao_segundos": 3,
      "tentativas": 2
    }
  ]
}
```

- `id`: minúsculas, dígitos, `-` ou `_`, único no workflow.
- `depende_de`: estações que precisam concluir antes; dependência
  desconhecida, repetida, auto-dependência e **ciclo** (com o caminho
  do ciclo na mensagem) são recusados na validação.
- `tentativas`: máximo de tentativas (1–10, padrão 1) — a alavanca de
  retry.
- `falhas_simuladas`: quantas primeiras tentativas falham **na
  simulação** (declarado por você, nunca sorteado). Se as falhas
  esgotarem as tentativas, o nó termina em `falha` e quem depende dele
  fica `bloqueado`.
- `parametros`: livres; nomes como `token`, `senha`, `chave_api`,
  `authorization` etc. são **sempre mascarados** na saída, na UI e nos
  logs — o exemplo acima aparece como `token=••••1234`. Nunca grave
  segredo de verdade num workflow versionado.

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara600 demo                                   # ensaio determinístico offline
./bin/ara600 validar exemplo/workflow-exemplo.json  # ordem, níveis, caminho crítico (JSON)
./bin/ara600 executar exemplo/workflow-exemplo.json # simulação local com retry (JSON)
./bin/ara600 serve                                  # mesa de manobra em http://127.0.0.1:6000
./bin/ara600 grafico                                # regenera assets/grafico.svg
./bin/ara600 --help                                 # ajuda completa
./bin/ara600 --version                              # ARA 600 Orquestrador 1.0.0
```

`executar` sai com código **3** se algum nó terminar em falha ou
bloqueado (o JSON da simulação sai do mesmo jeito), **1** em erro de
validação/arquivo e **2** em uso incorreto — dá para usar em script e
CI como porteira do desenho do workflow.

### Rede de verdade (só quando você mandar)

Por padrão, **nada** sai da máquina: demo, testes, CI, API web e
`executar` são 100% locais, mesmo para nós HTTP. A única exceção é
explícita:

```sh
./bin/ara600 executar meu-workflow.json --permitir-rede
```

Com essa flag, nós com `"servico": "http"` e `parametros.url`
declarada **por você** fazem a requisição de verdade (`acao` = `GET`
ou `POST`, `parametros.corpo` opcional no POST, timeout de 10s, HTTP
≥ 400 conta como tentativa falha e entra no retry). URL com credencial
embutida é recusada, e segredos nunca entram no log. Os demais nós
seguem simulados, e a saída rotula o modo como `rede-permitida`.

## Interface web — a mesa de manobra

`./bin/ara600 serve` sobe a mesa em **http://127.0.0.1:6000** (só
localhost): quadro de vias com as estações e trilhos da demo (caminho
crítico em vermelho), **banco de alavancas clicável** — puxe uma
alavanca ou clique numa estação para ver a ficha dela (serviço, nível,
duração, tentativas, parâmetros mascarados) —, o **quadro de horários**
com o JSON editável e o **livro de manobras**. "Conferir os trilhos"
valida seu JSON; "puxar a alavanca-mestra" roda a simulação e acende
os sinais estação a estação (amarelo executando, verde ok, vermelho
falha/bloqueado). A página nunca acessa rede externa.

## API JSON (local)

| Rota | Método | O que devolve |
|---|---|---|
| `/` | GET | a mesa de manobra |
| `/api/health` | GET | `{"status":"ok","agente":"ARA 600 — Orquestrador","versao":"1.0.0","rede_externa":false}` |
| `/api/demo` | GET | análise + simulação do workflow de exemplo |
| `/api/validar` | POST (JSON do workflow) | análise: ordem topológica, níveis, caminho crítico, parâmetros mascarados |
| `/api/executar` | POST (JSON do workflow) | simulação local: eventos, estados, retries, duração total |

Erros voltam como `{"erro": "..."}` com 400 (workflow inválido), 404
(rota desconhecida) ou 405 (método errado); corpo limitado a 1 MiB e
`Cache-Control: no-store` em tudo.

## Testes

```sh
make test    # go vet + go test ./... (13 testes)
make check   # testes + grafico byte a byte + demo/validar/executar
make assets  # regenera print.png e demo.gif (Python + PIL)
```

Os testes cobrem os valores fixos da demo, ordem topológica e níveis,
ciclo com caminho, todas as validações, máscara de segredos (inclusive
aninhados), retry com falha e bloqueio de dependentes, nó HTTP sem
rede sendo simulado, gráfico determinístico e a API inteira
(página, health, demo, validar, executar e erros).

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1`, não
registra requisições, não grava seu workflow em disco e mascara
segredos em qualquer saída. Sem IA, sem nuvem, sem conta, sem
telemetria — é uma ferramenta determinística de desenho e ensaio de
workflows, e a simulação é sempre rotulada como simulação.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
