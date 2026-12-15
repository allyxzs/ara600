#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 600.

Cena: mesa de manobra ferroviária com as 8 estações reais da demo
(Publicação da manhã), trilhos entre dependências, caminho crítico em
vermelho e banco de alavancas. O GIF anima uma luz de trem percorrendo
o caminho crítico e acendendo os sinais estação a estação.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
LARG, ALT = 820, 460

VERDE_ESCURO = (20, 31, 24)
VERDE_QUADRO = (22, 36, 27)
VERDE_ESTACAO = (34, 56, 43)
MADEIRA = (74, 50, 32)
MADEIRA_CLARA = (90, 61, 36)
LATAO = (201, 162, 39)
CREME = (242, 231, 201)
CINZA_VERDE = (185, 196, 180)
VERMELHO = (214, 69, 65)
VERDE_SINAL = (87, 196, 106)
AMARELO = (232, 185, 60)
TRILHO = (125, 145, 127)

# Estações da demo: (id, servico.acao, duracao, nivel, linha, critica)
ESTACOES = [
    ("coletar-pedidos", "api-pedidos.listar", "4s", 0, 0, True),
    ("validar-estoque", "estoque.conferir", "3s", 1, 0, False),
    ("conferir-pagamentos", "pagamentos.conciliar", "5s", 1, 1, True),
    ("emitir-faturas", "faturamento.emitir", "6s", 2, 0, True),
    ("atualizar-planilha", "planilha.gravar", "2s", 3, 0, False),
    ("enviar-emails", "email.enviar", "3s", 3, 1, True),
    ("avisar-equipe", "chat.publicar", "1s", 4, 0, True),
    ("arquivar", "arquivo.guardar", "2s", 5, 0, True),
]
ARESTAS = [
    ("coletar-pedidos", "validar-estoque"),
    ("coletar-pedidos", "conferir-pagamentos"),
    ("validar-estoque", "emitir-faturas"),
    ("conferir-pagamentos", "emitir-faturas"),
    ("emitir-faturas", "atualizar-planilha"),
    ("emitir-faturas", "enviar-emails"),
    ("atualizar-planilha", "avisar-equipe"),
    ("enviar-emails", "avisar-equipe"),
    ("avisar-equipe", "arquivar"),
]
CRITICO = ["coletar-pedidos", "conferir-pagamentos", "emitir-faturas",
           "enviar-emails", "avisar-equipe", "arquivar"]
CAIXA_L, CAIXA_A = 108, 46


def fonte(tamanho, negrito=False):
    candidatos = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    ]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def posicao(est):
    _, _, _, nivel, linha, _ = est
    x = 34 + nivel * 128
    # Níveis com 2 estações: linhas 0/1; nível único: centralizado.
    duplo = nivel in (1, 3)
    y = 118 + linha * 104 if duplo else 170
    return x, y


POS = {e[0]: posicao(e) for e in ESTACOES}


def centro(id_):
    x, y = POS[id_]
    return x + CAIXA_L / 2, y + CAIXA_A / 2


def curva(p1, p2, passos=24):
    """Curva cúbica simples entre estações (saída/entrada horizontais)."""
    x1, y1 = p1[0] + CAIXA_L, p1[1] + CAIXA_A / 2
    x2, y2 = p2[0], p2[1] + CAIXA_A / 2
    pontos = []
    for i in range(passos + 1):
        t = i / passos
        cx1, cx2 = x1 + 30, x2 - 30
        x = ((1 - t) ** 3 * x1 + 3 * (1 - t) ** 2 * t * cx1
             + 3 * (1 - t) * t ** 2 * cx2 + t ** 3 * x2)
        y = ((1 - t) ** 3 * y1 + 3 * (1 - t) ** 2 * t * y1
             + 3 * (1 - t) * t ** 2 * y2 + t ** 3 * y2)
        pontos.append((x, y))
    return pontos


def caminho_critico_pontos():
    pontos = [centro(CRITICO[0])]
    for a, b in zip(CRITICO, CRITICO[1:]):
        pontos += curva(POS[a], POS[b])[4:]
        pontos.append(centro(b))
    return pontos


def desenhar(progresso):
    """progresso 0..1 = posição da luz do trem no caminho crítico."""
    img = Image.new("RGB", (LARG, ALT), VERDE_ESCURO)
    d = ImageDraw.Draw(img)
    # Moldura de madeira + filete de latão.
    d.rounded_rectangle([6, 6, LARG - 7, ALT - 7], 18, fill=(26, 42, 32),
                        outline=MADEIRA, width=10)
    d.rounded_rectangle([18, 18, LARG - 19, ALT - 19], 12, outline=LATAO, width=2)
    # Placa.
    d.text((34, 30), "ARA 600 — Orquestrador", font=fonte(26, True), fill=CREME)
    d.text((34, 64), "Publicação da manhã · 8 estações · 6 níveis · caminho crítico 21s · simulação 30s, 2 retries",
           font=fonte(13), fill=CINZA_VERDE)
    d.ellipse([LARG - 62, 32, LARG - 42, 52], fill=VERDE_SINAL, outline=(14, 21, 17), width=2)
    d.text((LARG - 118, 62), "via livre", font=fonte(12), fill=CINZA_VERDE)
    # Quadro de vias.
    d.rounded_rectangle([26, 92, LARG - 27, 292], 10, fill=VERDE_QUADRO, outline=(14, 21, 17), width=2)
    criticas = set(zip(CRITICO, CRITICO[1:]))
    for a, b in ARESTAS:
        cor, larg = (VERMELHO, 4) if (a, b) in criticas else (TRILHO, 3)
        d.line(curva(POS[a], POS[b]), fill=cor, width=larg, joint="curve")
    # Quais estações críticas a luz já alcançou?
    alcancadas = set()
    if progresso > 0:
        indice = min(len(CRITICO) - 1, int(progresso * len(CRITICO)))
        alcancadas = set(CRITICO[:indice + 1])
    for est in ESTACOES:
        id_, servico, dur, _, _, critica = est
        x, y = POS[id_]
        borda = VERMELHO if critica else LATAO
        fundo = (56, 38, 34) if critica else VERDE_ESTACAO
        d.rounded_rectangle([x, y, x + CAIXA_L, y + CAIXA_A], 8, fill=fundo, outline=borda, width=2)
        if id_ in alcancadas or progresso >= 1:
            sinal = VERDE_SINAL
        elif critica:
            sinal = AMARELO
        else:
            sinal = (90, 107, 93)
        d.ellipse([x + 7, y + 7, x + 19, y + 19], fill=sinal, outline=(14, 21, 17), width=2)
        nome = id_ if len(id_) <= 17 else id_[:16] + "…"
        d.text((x + 23, y + 6), nome, font=fonte(9, True), fill=CREME)
        d.text((x + 8, y + 27), f"{servico.split('.')[0]} · {dur}", font=fonte(10), fill=CINZA_VERDE)
    # Luz do trem sobre o trilho crítico.
    if 0 < progresso < 1:
        pontos = caminho_critico_pontos()
        i = min(len(pontos) - 1, int(progresso * len(pontos)))
        x, y = pontos[i]
        d.ellipse([x - 13, y - 13, x + 13, y + 13], fill=(255, 240, 180))
        d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=(255, 205, 60), outline=(120, 80, 0), width=2)
    # Banco de alavancas.
    d.rounded_rectangle([26, 306, LARG - 27, 404], 10, fill=MADEIRA_CLARA, outline=(46, 31, 18), width=2)
    for i, est in enumerate(ESTACOES):
        cx = 78 + i * 96
        base_y = 388
        # Alavanca puxada conforme a luz passa pela estação.
        puxada = est[0] in alcancadas or progresso >= 1
        angulo = math.radians(28 if puxada else -28)
        topo = (cx + 52 * math.sin(angulo), base_y - 52 * math.cos(angulo))
        d.line([cx - 12, base_y, cx + 12, base_y], fill=(14, 21, 17), width=5)
        d.line([(cx, base_y), topo], fill=(217, 217, 217), width=5)
        d.ellipse([topo[0] - 11, topo[1] - 11, topo[0] + 11, topo[1] + 11],
                  fill=(176, 42, 38), outline=(95, 19, 15), width=2)
        rotulo = est[0].split("-")[0]
        d.text((cx - d.textlength(rotulo, font=fonte(10)) / 2, 392), rotulo,
               font=fonte(10), fill=CREME)
    d.text((34, 418), "simulação local determinística — nenhuma conexão real · segredos mascarados (••••1234)",
           font=fonte(12), fill=CINZA_VERDE)
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    desenhar(1.0).save(os.path.join(assets, "print.png"))
    quadros = [desenhar(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
