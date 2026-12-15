#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara804 demo` — paleta e contrastes parseados na hora.
A cena é a mesa de prova do ateliê: papel kraft, régua de metal, folha
de prova com o monograma do Café Aurora, leque de amostras e potes de
tinta. No GIF o leque abre e o carimbo PROVA Nº 804 desce na folha."""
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
    return ImageFont.truetype(FD + nome, tam)


SERIF = lambda t: fonte("DejaVuSerif.ttf", t)          # noqa: E731
SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)   # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif-Italic.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)        # noqa: E731
MONO_B = lambda t: fonte("DejaVuSansMono-Bold.ttf", t)  # noqa: E731


def ler_demo():
    saida = subprocess.run(
        [str(RAIZ / "bin" / "ara804"), "demo"],
        capture_output=True, text=True, check=True, cwd=RAIZ,
    ).stdout
    padrao = re.compile(
        r"^\s{2}(.+?)\s{2,}(\S+)\s+(#[0-9A-F]{6})\s+matiz\s+([\d.]+)°\s+"
        r"sobre branco\s+([\d.]+) \((\S+(?: \S+)?)\)",
        re.M,
    )
    amostras = [
        {"nome": n.strip(), "papel": p, "hex": hx, "matiz": float(m),
         "contraste": float(c), "nivel": nv}
        for n, p, hx, m, c, nv in padrao.findall(saida)
    ]
    if len(amostras) != 5:
        sys.exit(f"demo inesperada: {len(amostras)} amostras parseadas")
    forma = re.search(r'forma "([^"]+)"', saida).group(1)
    return amostras, forma


def rgb(hexcor):
    return tuple(int(hexcor[i:i + 2], 16) for i in (1, 3, 5))


KRAFT = (200, 168, 120)
KRAFT_CLARO = (211, 180, 137)
TINTA_TEXTO = (61, 44, 23)
MARROM = (90, 67, 38)
PAPEL = (253, 248, 236)


def girar(x, y, cx, cy, graus):
    rad = math.radians(graus)
    dx, dy = x - cx, y - cy
    return (cx + dx * math.cos(rad) - dy * math.sin(rad),
            cy + dx * math.sin(rad) + dy * math.cos(rad))


def ret_girado(d, cx, cy, w, h, graus, **kw):
    pts = [girar(cx - w / 2, cy - h, cx, cy, graus),
           girar(cx + w / 2, cy - h, cx, cy, graus),
           girar(cx + w / 2, cy, cx, cy, graus),
           girar(cx - w / 2, cy, cx, cy, graus)]
    d.polygon(pts, **kw)
    return pts


def cena(amostras, forma, abertura=1.0, carimbo=1.0):
    """abertura 0..1 abre o leque; carimbo 0..1 desce o carimbo."""
    img = Image.new("RGB", (L, A), KRAFT)
    d = ImageDraw.Draw(img, "RGBA")
    d.rectangle([10, 10, L - 10, A - 10], fill=KRAFT_CLARO, outline=MARROM, width=2)
    # textura do kraft
    for x in range(14, L - 14, 9):
        d.line([(x, 14), (x, A - 14)], fill=(90, 67, 38, 14))
    # régua de metal
    d.rectangle([0, 0, L, 30], fill=(207, 198, 174))
    d.line([(0, 30), (L, 30)], fill=(138, 122, 88), width=2)
    for i in range(0, L, 12):
        alt = 18 if i % 60 == 0 else 10
        d.line([(i, 0), (i, alt)], fill=(109, 92, 61), width=1)
    for i in range(0, 14):
        d.text((i * 60 + 3, 18), str(i), font=MONO(9), fill=(109, 92, 61))

    # folha de prova (esquerda), levemente torta via sombra deslocada
    fx, fy, fw, fh = 44, 58, 330, 366
    d.rectangle([fx + 8, fy + 10, fx + fw + 8, fy + fh + 10], fill=(61, 44, 23, 90))
    d.rectangle([fx, fy, fx + fw, fy + fh], fill=PAPEL, outline=(180, 155, 109))
    for (tx, ty, ang) in [(fx + 34, fy - 8, -38), (fx + fw - 34, fy - 8, 38)]:
        pts = [girar(tx - 42, ty - 11, tx, ty, ang), girar(tx + 42, ty - 11, tx, ty, ang),
               girar(tx + 42, ty + 11, tx, ty, ang), girar(tx - 42, ty + 11, tx, ty, ang)]
        d.polygon(pts, fill=(232, 214, 160, 190), outline=(138, 107, 66, 140))

    base = rgb(amostras[0]["hex"])
    apoio = rgb(amostras[1]["hex"])
    tinta = rgb(amostras[4]["hex"])
    # grade de construção + monograma (quadrado girado da demo)
    cx, cy, r = fx + fw // 2, fy + 128, 78
    for rr in (r, r * 2 // 3, r // 3):
        d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], outline=(155, 139, 116), width=1)
    d.line([(cx, cy - r - 12), (cx, cy + r + 12)], fill=(155, 139, 116))
    d.line([(cx - r - 12, cy), (cx + r + 12, cy)], fill=(155, 139, 116))
    d.rectangle([cx - 58, cy - 58, cx + 58, cy + 58], outline=apoio, width=9)
    d.polygon([(cx, cy - 58), (cx + 58, cy), (cx, cy + 58), (cx - 58, cy)], fill=base)
    d.text((cx, cy + r + 16), "C A", font=SERIF_B(19), fill=tinta, anchor="ma")
    d.text((cx, fy + 252), "Café Aurora", font=SERIF_B(30), fill=tinta, anchor="ma")
    d.text((cx, fy + 292), "A casa do pão bem-feito.", font=SERIF_I(15), fill=MARROM, anchor="ma")
    d.line([(fx + 26, fy + 322), (fx + fw - 26, fy + 322)], fill=(179, 155, 109))
    d.text((fx + 26, fy + 330),
           f"forma: {forma} · base {amostras[0]['hex']}",
           font=MONO(12), fill=TINTA_TEXTO)
    # carimbo descendo
    if carimbo > 0:
        escala = 1.6 - 0.6 * carimbo
        alpha = int(90 + 140 * carimbo)
        cw, ch = int(150 * escala), int(34 * escala)
        sx, sy = fx + 18, fy + 16
        camada = Image.new("RGBA", (cw + 8, ch + 8), (0, 0, 0, 0))
        cd = ImageDraw.Draw(camada)
        cd.rounded_rectangle([3, 3, cw + 3, ch + 3], 6, outline=(163, 59, 34, alpha), width=3)
        cd.text(((cw + 6) / 2, (ch + 6) / 2), "PROVA Nº 804",
                font=MONO_B(int(16 * escala)), fill=(163, 59, 34, alpha), anchor="mm")
        camada = camada.rotate(3, expand=True, resample=Image.BICUBIC)
        img.paste(camada, (sx, sy), camada)
        d = ImageDraw.Draw(img, "RGBA")

    # leque de amostras (direita)
    d.text((596, 52), "leque de tintas", font=SERIF_B(22), fill=TINTA_TEXTO, anchor="ma")
    d.text((596, 82), "harmonia análoga · contraste WCAG",
           font=SERIF_I(13), fill=MARROM, anchor="ma")
    px, py = 596, 408
    angulos = [-52, -26, 0, 26, 52]
    ordem = [0, 4, 1, 3, 2]  # centro por cima
    for i in ordem:
        a = amostras[i]
        ang = angulos[i] * abertura
        cor = rgb(a["hex"])
        ret_girado(d, px + 5, py + 6, 92, 252, ang, fill=(61, 44, 23, 70))
        pts = ret_girado(d, px, py, 92, 252, ang, fill=cor, outline=TINTA_TEXTO)
        # rótulo no topo da amostra
        topo = [girar(px - 46, py - 252, px, py, ang), girar(px + 46, py - 252, px, py, ang),
                girar(px + 46, py - 252 + 74, px, py, ang), girar(px - 46, py - 252 + 74, px, py, ang)]
        d.polygon(topo, fill=(247, 240, 223), outline=TINTA_TEXTO)
        # textos do rótulo desenhados girados via camada
        camada = Image.new("RGBA", (92, 74), (0, 0, 0, 0))
        cd = ImageDraw.Draw(camada)
        curto = a["nome"].replace("Vizinha ", "Viz. ")
        cd.text((46, 6), curto, font=SERIF_B(12), fill=TINTA_TEXTO, anchor="ma")
        cd.text((46, 26), a["hex"], font=MONO(12), fill=TINTA_TEXTO, anchor="ma")
        nivel = "sem AA" if a["nivel"] == "insuficiente" else a["nivel"]
        cd.text((46, 46), f"{a['contraste']:.2f} · {nivel}",
                font=MONO(11), fill=MARROM, anchor="ma")
        camada = camada.rotate(-ang, expand=True, resample=Image.BICUBIC)
        centro = girar(px, py - 252 + 37, px, py, ang)
        img.paste(camada, (int(centro[0] - camada.width / 2),
                           int(centro[1] - camada.height / 2)), camada)
        d = ImageDraw.Draw(img, "RGBA")
    d.ellipse([px - 16, py - 16, px + 16, py + 16], fill=(138, 107, 66), outline=TINTA_TEXTO, width=2)
    d.ellipse([px - 6, py - 6, px + 6, py + 6], fill=TINTA_TEXTO)
    # potes de tinta na base do leque
    for i, a in enumerate(amostras):
        x = 436 + i * 66
        d.rounded_rectangle([x, 420, x + 44, 448], 6, fill=rgb(a["hex"]),
                            outline=(61, 44, 23), width=2)
        d.rectangle([x + 3, 423, x + 41, 430], fill=(255, 255, 255, 90))
    return img


def main():
    amostras, forma = ler_demo()
    print_img = cena(amostras, forma, abertura=1.0, carimbo=1.0)
    print_img.save(RAIZ / "assets" / "print.png")
    quadros = []
    for i in range(12):
        t = i / 11
        abertura = min(1.0, t * 1.5)
        abertura = 1 - (1 - abertura) ** 2  # ease-out
        carimbo = max(0.0, min(1.0, (t - 0.55) / 0.3))
        quadros.append(cena(amostras, forma, abertura, carimbo))
    quadros[0].save(
        RAIZ / "assets" / "demo.gif", save_all=True,
        append_images=quadros[1:] + [quadros[-1]] * 3,
        duration=170, loop=0,
    )
    print(f"print.png e demo.gif gerados ({len(amostras)} amostras reais da demo)")


if __name__ == "__main__":
    main()
