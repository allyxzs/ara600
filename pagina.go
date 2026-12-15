package main

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// paginaHTML monta a mesa de manobra: quadro de vias com estações e
// trilhos (dados reais da demo, renderizados no servidor), banco de
// alavancas clicável, livro de manobras e o quadro de horários (JSON
// editável) que chama /api/validar e /api/executar — sempre simulação
// local, sem rede externa.
func paginaHTML() string {
	wf, a, sim := demoAnalise()

	// Posições das estações no quadro (coluna = nível).
	type ponto struct{ x, y int }
	pos := map[string]ponto{}
	for i, nivel := range a.Niveis {
		for j, id := range nivel {
			y := 148
			if len(nivel) > 1 {
				y = 52 + j*192
			}
			pos[id] = ponto{26 + i*186, y}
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

	var trilhos, estacoes, alavancas strings.Builder
	for _, n := range a.Nos {
		for _, dep := range n.DependeDe {
			p1, p2 := pos[dep], pos[n.ID]
			cor, larg := "#7d917f", 3
			if arestaCritica[dep+"→"+n.ID] {
				cor, larg = "#d64541", 5
			}
			fmt.Fprintf(&trilhos, `<path d="M %d %d C %d %d, %d %d, %d %d" fill="none" stroke="%s" stroke-width="%d" stroke-linecap="round"/>`,
				p1.x+150, p1.y+32, p1.x+186, p1.y+32, p2.x-36, p2.y+32, p2.x, p2.y+32, cor, larg)
		}
	}
	for _, n := range a.Nos {
		p := pos[n.ID]
		classe := "estacao"
		if critico[n.ID] {
			classe += " critica"
		}
		params := ""
		for _, c := range chavesOrdenadas(n.ParametrosMascarados) {
			params += fmt.Sprintf("%s=%v · ", c, n.ParametrosMascarados[c])
		}
		detalhe := fmt.Sprintf("%s.%s · nível %d · %s por tentativa · até %d tentativa(s)%s",
			n.Servico, n.Acao, n.Nivel, formatarSegundos(n.DuracaoSegundos), n.Tentativas,
			map[bool]string{true: " · no caminho crítico", false: ""}[critico[n.ID]])
		if params != "" {
			detalhe += " · " + strings.TrimSuffix(params, " · ")
		}
		fmt.Fprintf(&estacoes,
			`<button type="button" class="%s" id="est-%s" data-detalhe="%s" style="left:%dpx;top:%dpx">`+
				`<span class="sinal" aria-hidden="true"></span><strong>%s</strong>`+
				`<small>%s.%s · %s</small></button>`,
			classe, n.ID, html.EscapeString(detalhe), p.x, p.y,
			html.EscapeString(n.ID), html.EscapeString(n.Servico),
			html.EscapeString(n.Acao), formatarSegundos(n.DuracaoSegundos))
		fmt.Fprintf(&alavancas,
			`<button type="button" class="alavanca" data-alvo="est-%s" aria-label="Alavanca de %s">`+
				`<span class="haste"><span class="punho"></span></span><small>%s</small></button>`,
			n.ID, html.EscapeString(n.ID), html.EscapeString(n.ID))
	}

	// JSON editável com segredos já mascarados (nunca o valor cru na UI).
	mascarado := *wf
	mascarado.Nos = append([]No{}, wf.Nos...)
	for i := range mascarado.Nos {
		mascarado.Nos[i].Parametros = mascararParametros(wf.Nos[i].Parametros)
	}
	jsonEditavel, _ := json.MarshalIndent(mascarado, "", "  ")

	resumo := fmt.Sprintf("%d estações · %d trilhos · %d níveis · paralelismo máximo %d · caminho crítico %s (%s) · simulação %s, %d retries",
		a.TotalNos, a.TotalArestas, a.TotalNiveis, a.ParalelismoMaximo,
		strings.Join(a.CaminhoCritico, " → "), formatarSegundos(a.DuracaoCaminhoCriticoSeg),
		formatarSegundos(sim.DuracaoTotalSeg), sim.TotalRetries)

	pagina := modeloPagina
	pagina = strings.Replace(pagina, "__RESUMO__", html.EscapeString(resumo), 1)
	pagina = strings.Replace(pagina, "__TRILHOS__", trilhos.String(), 1)
	pagina = strings.Replace(pagina, "__ESTACOES__", estacoes.String(), 1)
	pagina = strings.Replace(pagina, "__ALAVANCAS__", alavancas.String(), 1)
	pagina = strings.Replace(pagina, "__JSON__", html.EscapeString(string(jsonEditavel)), 1)
	return pagina
}

const modeloPagina = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 600 — Orquestrador · mesa de manobra</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif;
    background: radial-gradient(1200px 700px at 50% -10%, #2c4436, #141f18 70%);
    color:#f2e7c9; padding:18px; }
  .mesa { max-width:1180px; margin:0 auto; background:linear-gradient(#24382c,#1a2a20);
    border:10px solid #4a3220; border-radius:18px; padding:20px 22px 26px;
    box-shadow: inset 0 0 0 2px #c9a227, 0 18px 40px rgba(0,0,0,.55); }
  .placa { display:flex; flex-wrap:wrap; gap:14px; align-items:center;
    justify-content:space-between; border-bottom:2px solid #c9a227; padding-bottom:12px; }
  h1 { margin:0; font-size:30px; letter-spacing:.5px; }
  h1 .num { color:#c9a227; }
  .slogan { margin:4px 0 0; font-style:italic; color:#cfe0cb; }
  .sinais-gerais { display:flex; gap:10px; align-items:center; font-family:monospace; font-size:12px; color:#b9c4b4; }
  .lampada { width:16px; height:16px; border-radius:50%; background:#57c46a;
    box-shadow:0 0 12px #57c46a; border:2px solid #0e1511; display:inline-block; }
  .resumo { font-family:monospace; font-size:13px; color:#e8dcc0; background:#101a13;
    border:1px solid #3c5a46; border-radius:8px; padding:10px 12px; margin:14px 0; overflow-x:auto; white-space:nowrap; }
  .quadro { position:relative; height:372px; overflow-x:auto; overflow-y:hidden;
    background:
      repeating-linear-gradient(0deg, transparent 0 35px, rgba(201,162,39,.06) 35px 36px),
      repeating-linear-gradient(90deg, transparent 0 35px, rgba(201,162,39,.06) 35px 36px),
      #16241b;
    border:2px solid #0e1511; border-radius:12px; }
  .quadro svg { position:absolute; left:0; top:0; }
  .estacao { position:absolute; width:150px; min-height:64px; text-align:left; cursor:pointer;
    background:linear-gradient(#2b4636,#22382b); color:#f2e7c9; border:2px solid #c9a227;
    border-radius:10px; padding:8px 10px 8px 30px; font-family:monospace; }
  .estacao strong { display:block; font-size:12px; word-break:break-all; }
  .estacao small { color:#b9c4b4; font-size:11px; }
  .estacao.critica { border-color:#d64541; background:linear-gradient(#46302b,#382622); }
  .estacao.selecionada { outline:3px solid #f2e7c9; outline-offset:2px; }
  .sinal { position:absolute; left:9px; top:10px; width:14px; height:14px; border-radius:50%;
    background:#5a6b5d; border:2px solid #0e1511; }
  .estacao.executando .sinal { background:#e8b93c; box-shadow:0 0 12px #e8b93c; }
  .estacao.ok .sinal { background:#57c46a; box-shadow:0 0 12px #57c46a; }
  .estacao.falha .sinal, .estacao.bloqueado .sinal { background:#d64541; box-shadow:0 0 12px #d64541; }
  .banco { margin-top:16px; background:linear-gradient(#5a3d24,#46301c); border:2px solid #2e1f12;
    border-radius:12px; padding:14px 10px 8px; display:flex; gap:6px; overflow-x:auto; }
  .alavanca { flex:1 0 104px; background:none; border:none; cursor:pointer; color:#f2e7c9;
    font-family:monospace; padding:0 2px 6px; }
  .alavanca .haste { display:block; position:relative; height:86px; margin:0 auto; width:34px;
    background:linear-gradient(90deg, transparent 14px, #0e1511 14px 20px, transparent 20px); }
  .alavanca .haste::after { content:""; position:absolute; left:50%; bottom:8px; width:6px; height:64px;
    background:linear-gradient(#d9d9d9,#8a8a8a); border-radius:3px; transform-origin:bottom center;
    transform:translateX(-50%) rotate(-26deg); transition:transform .35s ease; }
  .alavanca .punho { position:absolute; left:50%; bottom:62px; width:24px; height:24px; border-radius:50%;
    background:radial-gradient(circle at 35% 30%, #ff8a80, #b02a26 70%); border:2px solid #5f130f;
    transform:translateX(-26px); transition:transform .35s ease; z-index:1; }
  .alavanca.puxada .haste::after { transform:translateX(-50%) rotate(26deg); }
  .alavanca.puxada .punho { transform:translateX(2px); }
  .alavanca small { display:block; font-size:10px; word-break:break-all; color:#e8dcc0; }
  .plaqueta { min-height:24px; margin:12px 2px 0; font-family:monospace; font-size:13px; color:#e8dcc0; }
  .inferior { display:grid; grid-template-columns:1fr 1fr; gap:16px; margin-top:16px; }
  @media (max-width:820px){ .inferior{grid-template-columns:1fr;} }
  .painel { background:#101a13; border:1px solid #3c5a46; border-radius:12px; padding:14px; }
  .painel h2 { margin:0 0 10px; font-size:17px; color:#c9a227; }
  textarea { width:100%; height:300px; background:#0b120d; color:#d7e8d2; border:1px solid #3c5a46;
    border-radius:8px; padding:10px; font-family:monospace; font-size:12px; }
  .botoes { display:flex; gap:10px; margin-top:10px; flex-wrap:wrap; }
  button.acao { font-family:Georgia,serif; font-size:15px; cursor:pointer; border-radius:8px;
    padding:9px 16px; border:2px solid #c9a227; background:#24382c; color:#f2e7c9; }
  button.acao:hover { background:#2e4a38; }
  button.acao.principal { background:#8c2b26; border-color:#d64541; }
  #livro { font-family:monospace; font-size:12px; line-height:1.65; height:352px; overflow-y:auto;
    white-space:pre-wrap; color:#cfe0cb; }
  #livro .erro { color:#ff9d97; }
  .nota { color:#b9c4b4; font-size:13px; margin-top:14px; }
  code { color:#e8dcc0; }
</style>
</head>
<body>
<main class="mesa">
  <div class="placa">
    <div>
      <h1><span class="num">ARA 600</span> — Orquestrador</h1>
      <p class="slogan">A mesa de manobra dos seus workflows: trilhos entre serviços, alavancas com retry.</p>
    </div>
    <div class="sinais-gerais"><span class="lampada" aria-hidden="true"></span> via livre · só nesta máquina (127.0.0.1:6000)</div>
  </div>

  <p class="resumo">__RESUMO__</p>

  <section class="quadro" aria-label="Quadro de vias do workflow de exemplo">
    <svg width="1160" height="372" aria-hidden="true">__TRILHOS__</svg>
    __ESTACOES__
  </section>

  <section class="banco" aria-label="Banco de alavancas">__ALAVANCAS__</section>
  <p class="plaqueta" id="plaqueta">Puxe uma alavanca (ou clique numa estação) para ver a ficha dela. Vermelho = caminho crítico.</p>

  <div class="inferior">
    <section class="painel">
      <h2>Quadro de horários — workflow em JSON</h2>
      <textarea id="json" spellcheck="false" aria-label="Workflow em JSON">__JSON__</textarea>
      <div class="botoes">
        <button type="button" class="acao" id="btn-validar">Conferir os trilhos (validar)</button>
        <button type="button" class="acao principal" id="btn-executar">Puxar a alavanca-mestra (simular)</button>
      </div>
      <p class="nota">A simulação é <strong>local e determinística</strong>: nenhuma conexão real é feita nesta página,
      nem para nós <code>http</code>. Rede de verdade só pela CLI, com <code>--permitir-rede</code> e URL declarada por você.
      Segredos aparecem sempre mascarados (<code>••••1234</code>).</p>
    </section>
    <section class="painel">
      <h2>Livro de manobras</h2>
      <div id="livro">Aguardando manobra… valide o quadro ou puxe a alavanca-mestra.</div>
    </section>
  </div>
</main>
<script>
(function(){
  var plaqueta = document.getElementById('plaqueta');
  var livro = document.getElementById('livro');
  function selecionar(est){
    document.querySelectorAll('.estacao.selecionada').forEach(function(e){e.classList.remove('selecionada');});
    if(est){ est.classList.add('selecionada');
      plaqueta.textContent = est.id.replace('est-','') + ' — ' + est.getAttribute('data-detalhe'); }
  }
  document.querySelectorAll('.estacao').forEach(function(est){
    est.addEventListener('click', function(){ selecionar(est); });
  });
  document.querySelectorAll('.alavanca').forEach(function(al){
    al.addEventListener('click', function(){
      al.classList.toggle('puxada');
      selecionar(document.getElementById(al.getAttribute('data-alvo')));
    });
  });
  function escrever(texto, erro){
    livro.innerHTML = '';
    var span = document.createElement('span');
    if(erro) span.className = 'erro';
    span.textContent = texto;
    livro.appendChild(span);
  }
  function postar(rota){
    return fetch(rota, {method:'POST', headers:{'Content-Type':'application/json'},
      body: document.getElementById('json').value}).then(function(r){
        return r.json().then(function(j){ return {status:r.status, corpo:j}; });
      });
  }
  document.getElementById('btn-validar').addEventListener('click', function(){
    postar('/api/validar').then(function(res){
      if(res.status !== 200){ escrever('Sinal vermelho: ' + (res.corpo.erro || res.status), true); return; }
      var a = res.corpo;
      escrever('Trilhos conferidos: ' + a.nome + '\n' +
        a.total_nos + ' estações · ' + a.total_arestas + ' trilhos · ' + a.total_niveis +
        ' níveis · paralelismo máximo ' + a.paralelismo_maximo + '\n' +
        'ordem: ' + a.ordem_topologica.join(' → ') + '\n' +
        'caminho crítico: ' + a.caminho_critico.join(' → ') + ' = ' +
        a.duracao_caminho_critico_segundos + 's (fila única: ' +
        a.duracao_sequencial_segundos + 's, ganho ' + a.ganho_paralelismo + 'x)');
    }).catch(function(e){ escrever('Falha ao falar com a mesa local: ' + e, true); });
  });
  document.getElementById('btn-executar').addEventListener('click', function(){
    postar('/api/executar').then(function(res){
      if(res.status !== 200){ escrever('Sinal vermelho: ' + (res.corpo.erro || res.status), true); return; }
      var sim = res.corpo;
      document.querySelectorAll('.estacao').forEach(function(e){
        e.classList.remove('executando','ok','falha','bloqueado'); });
      escrever(sim.rotulo + '\n');
      sim.eventos.forEach(function(ev, i){
        setTimeout(function(){
          var est = document.getElementById('est-' + ev.no);
          if(est){
            if(ev.tipo === 'inicio') est.classList.add('executando');
            if(ev.tipo === 'ok'){ est.classList.remove('executando'); est.classList.add('ok'); }
            if(ev.tipo === 'falha' || ev.tipo === 'bloqueado'){
              est.classList.remove('executando'); est.classList.add(ev.tipo); }
          }
          livro.textContent += 't=' + ev.tempo_segundos + 's  ' + ev.no + '  ' +
            ev.tipo + ' — ' + ev.detalhe + '\n';
          livro.scrollTop = livro.scrollHeight;
          if(i === sim.eventos.length - 1){
            livro.textContent += '\nResultado: ' + sim.nos_ok + ' ok · ' + sim.nos_falha +
              ' falha · ' + sim.nos_bloqueados + ' bloqueado · ' + sim.total_tentativas +
              ' tentativas (' + sim.total_retries + ' retries) · duração total ' +
              sim.duracao_total_segundos + 's';
          }
        }, 420 * (i + 1));
      });
    }).catch(function(e){ escrever('Falha ao falar com a mesa local: ' + e, true); });
  });
})();
</script>
</body>
</html>
`
