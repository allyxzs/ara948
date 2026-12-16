#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara948 demo` — perdas por rodada, clientes, normas e
pesos finais parseados na hora. Cena: colmeia de madeira, rainha no
centro, um favo hexagonal por cliente, abelhas levando o mel (pesos)
e o zangão ruidoso marcado como expulso."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, int(round(tam)))


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731
MONO_B = lambda t: fonte("DejaVuSansMono-Bold.ttf", t)  # noqa: E731

MADEIRA = (46, 32, 16)
CERA = (247, 227, 172)
CERA_ESCURA = (138, 90, 18)
MEL = (242, 179, 61)
MARROM = (90, 60, 8)
VERMELHO = (142, 47, 28)


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara948"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    rodadas = [(int(m.group(1)), float(m.group(2)), float(m.group(3)))
               for m in re.finditer(
                   r"^rodada (\d+): perda_mse=([\d.]+) precisao_brinquedo_pct=([\d.]+)",
                   saida, re.M)]
    clientes = [(m.group(1).strip(), float(m.group(2)), "EXCLUÍDO" in m.group(3))
                for m in re.finditer(
                    r"^cliente (.+?)\s+norma_delta=([\d.]+) (.+)$", saida, re.M)]
    perda_ini = float(re.search(r"perda_inicial_mse: ([\d.]+)", saida).group(1))
    pesos = re.search(r"pesos_finais: \[(.+)\]", saida).group(1)
    if len(rodadas) != 8 or len(clientes) != 6:
        sys.exit(f"demo inesperada: {len(rodadas)} rodadas, {len(clientes)} clientes")
    return rodadas, clientes, perda_ini, pesos


def hexagono(d, cx, cy, raio, **kw):
    pontos = [(cx + raio * math.cos(math.pi / 3 * i + math.pi / 6),
               cy + raio * math.sin(math.pi / 3 * i + math.pi / 6))
              for i in range(6)]
    d.polygon(pontos, **kw)
    return pontos


def abelha(d, x, y):
    d.ellipse([x - 13, y - 9, x + 13, y + 9], fill=MEL, outline=MARROM, width=1)
    for dx in (-6, 1, 8):
        d.line([(x + dx, y - 8), (x + dx, y + 8)], fill=(61, 42, 8), width=4)
    d.ellipse([x - 8, y - 18, x + 8, y - 6], fill=(255, 255, 255, 190),
              outline=(200, 190, 160))
    d.polygon([(x + 13, y - 3), (x + 20, y), (x + 13, y + 3)], fill=(61, 42, 8))


def cena(rodadas, clientes, perda_ini, pesos, rodada_atual=8, voo=1.0):
    img = Image.new("RGB", (L, A), MADEIRA)
    d = ImageDraw.Draw(img, "RGBA")
    for x in range(0, L, 122):  # tábuas da caixa
        d.line([(x, 0), (x, A)], fill=(53, 37, 16), width=4)
    d.rounded_rectangle([14, 14, L - 14, A - 14], 8, fill=(243, 214, 138),
                        outline=(107, 74, 30), width=6)
    # favos de fundo
    for linha in range(6):
        for coluna in range(12):
            hexagono(d, 60 + coluna * 66 + (linha % 2) * 33, 70 + linha * 66, 30,
                     outline=(222, 190, 110), width=2)
    d.text((36, 28), "ARA 948 · Colmeia Federada", font=SERIF_B(26), fill=MARROM)
    d.text((36, 62), "só o mel (os pesos) chega à rainha — os dados ficam no favo",
           font=SERIF_I(14.5), fill=(122, 85, 20))

    cx, cy = 300, 240
    posicoes = []
    for i, (nome, norma, excluido) in enumerate(clientes):
        ang = i / len(clientes) * math.pi * 2 - math.pi / 2
        x, y = cx + math.cos(ang) * 205, cy + math.sin(ang) * 110
        posicoes.append((x, y))
        if excluido:
            hexagono(d, x, y, 58, fill=(216, 201, 163), outline=VERMELHO, width=3)
        else:
            hexagono(d, x, y, 58, fill=(251, 238, 192), outline=CERA_ESCURA, width=3)
        curto = nome.replace("Celular d", "Cel. d").replace("Notebook do ", "Note. ")
        curto = curto.replace("Tablet da ", "Tablet ").replace("Aparelho do ", "")
        d.text((x, y - 16), curto, font=SERIF_B(13), fill=MARROM, anchor="mm")
        d.text((x, y + 2), f"norma {norma:.3f}", font=MONO(11),
               fill=(122, 85, 20), anchor="mm")
        if excluido:
            d.text((x, y + 22), "ZANGÃO EXPULSO", font=MONO_B(11),
                   fill=VERMELHO, anchor="mm")
            d.line([(x - 42, y - 42), (x + 42, y + 42)], fill=VERMELHO, width=3)
        else:
            d.text((x, y + 22), "mel entregue", font=MONO(11),
                   fill=(122, 85, 20), anchor="mm")
    # abelhas voando dos favos aceitos para a rainha (antes da rainha,
    # para não tampar o texto dela)
    for i, (nome, norma, excluido) in enumerate(clientes):
        if excluido:
            continue
        x, y = posicoes[i]
        t = 0.28 + 0.5 * ((voo + i * 0.17) % 1.0)
        bx = x + (cx - x) * t
        by = y + (cy - y) * t - math.sin(t * math.pi) * 26
        abelha(d, bx, by)
    # rainha central
    hexagono(d, cx, cy, 74, fill=MEL, outline=CERA_ESCURA, width=4)
    d.text((cx, cy - 30), "RAINHA", font=SERIF_B(17), fill=(74, 47, 4), anchor="mm")
    d.text((cx, cy - 8), "FedAvg ponderado", font=MONO(11.5),
           fill=(74, 47, 4), anchor="mm")
    atual = rodadas[rodada_atual - 1]
    d.text((cx, cy + 12), f"rodada {atual[0]}/8", font=MONO_B(13),
           fill=(74, 47, 4), anchor="mm")
    d.text((cx, cy + 32), f"perda {atual[1]:.6f}", font=MONO(11.5),
           fill=(74, 47, 4), anchor="mm")
    # painel da curva de perda à direita
    px, py, pw, ph = 592, 118, 196, 238
    d.rounded_rectangle([px, py, px + pw, py + ph], 8, fill=(255, 248, 226),
                        outline=CERA_ESCURA, width=2)
    d.text((px + 12, py + 10), "perda MSE (log)", font=MONO_B(12), fill=MARROM)
    perdas = [perda_ini] + [r[1] for r in rodadas]
    logs = [math.log10(max(p, 1e-9)) for p in perdas]
    lo, hi = min(logs), max(logs)
    pontos = []
    for i, lg in enumerate(logs):
        x = px + 16 + i / (len(logs) - 1) * (pw - 32)
        y = py + 42 + (hi - lg) / (hi - lo) * (ph - 96)
        pontos.append((x, y))
    d.line(pontos[:rodada_atual + 1], fill=(201, 130, 26), width=3)
    for x, y in pontos[:rodada_atual + 1]:
        hexagono(d, x, y, 6, fill=MEL, outline=CERA_ESCURA, width=2)
    d.text((px + 12, py + ph - 44), f"{perda_ini:.4f} → {atual[1]:.6f}",
           font=MONO(12), fill=MARROM)
    d.text((px + 12, py + ph - 24), f"precisão brinquedo {atual[2]:.2f}%",
           font=MONO(11.5), fill=(122, 85, 20))
    d.text((36, A - 50), f"pesos finais [{pesos}] · 1 ruidoso excluído em cada rodada",
           font=MONO(12.5), fill=MARROM)
    d.text((36, A - 31), "simulação local · 127.0.0.1:9480 · dados nunca saem do cliente",
           font=MONO(11.5), fill=(122, 85, 20))
    return img


def main():
    rodadas, clientes, perda_ini, pesos = ler_demo()
    cena(rodadas, clientes, perda_ini, pesos).save(RAIZ / "assets" / "print.png")
    quadros = []
    for i in range(12):
        rodada = min(8, 1 + i * 8 // 11)
        quadros.append(cena(rodadas, clientes, perda_ini, pesos,
                            rodada_atual=rodada, voo=i / 11))
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("assets gerados: print.png e demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
