#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): etiqueta de
prateleira ampliada com os preços reais da demo (parseados da saída)."""
import re
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"
SANS = lambda t: ImageFont.truetype(FD + "DejaVuSans.ttf", t)  # noqa: E731
BOLD = lambda t: ImageFont.truetype(FD + "DejaVuSans-Bold.ttf", t)  # noqa: E731
MONO = lambda t: ImageFont.truetype(FD + "DejaVuSansMono.ttf", t)  # noqa: E731


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara541"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    grupos = re.findall(r"^(.+?) — melhor: (.+?) a (R\$ [\d,]+/\S+) \(economia de ([\d,]+)%", saida, re.M)
    cesta = re.search(r"Melhor loja única: (.+?) — (R\$ [\d,]+)", saida)
    mix = re.search(r"Mix item a item \((.+?)\): (R\$ [\d,]+)", saida)
    assert len(grupos) == 6 and cesta and mix, saida
    return grupos, cesta.groups(), mix.groups()


def cena(grupos, cesta, mix, quadro=0):
    img = Image.new("RGB", (L, A), (58, 63, 68))
    d = ImageDraw.Draw(img)
    for x in range(0, L, 92):
        d.rectangle([x, 0, x + 46, A], fill=(52, 57, 62))
    d.rectangle([30, 26, L - 30, 40], fill=(180, 186, 193))  # trilho
    d.rectangle([50, 36, L - 50, A - 26], fill=(255, 225, 53), outline=(25, 25, 25), width=4)
    d.rectangle([74, 54, 430, 86], fill=(212, 0, 0))
    d.text((88, 61), "OFERTA DE VERDADE", font=BOLD(20), fill="white")
    d.text((74, 94), "COMPRAS INTELIGENTES", font=BOLD(34), fill=(25, 25, 25))
    d.text((74, 134), "ARA 541 · preço por kg / L / unidade, sem letra miúda", font=SANS(17), fill=(25, 25, 25))
    # mini-etiquetas dos 3 primeiros produtos; destaque anima no GIF
    for i, (produto, loja, preco, eco) in enumerate(grupos[:3]):
        x = 74 + i * 232
        ativo = (quadro % 3) == i
        d.rectangle([x, 172, x + 214, 318], fill=(255, 253, 240),
                    outline=(212, 0, 0) if ativo else (25, 25, 25), width=5 if ativo else 3)
        d.text((x + 12, 184), produto.upper()[:13], font=BOLD(15), fill=(25, 25, 25))
        d.text((x + 12, 214), preco, font=BOLD(26), fill=(10, 122, 51) if ativo else (25, 25, 25))
        d.text((x + 12, 252), loja, font=SANS(16), fill=(25, 25, 25))
        d.text((x + 12, 278), f"economia {eco}% vs pior", font=SANS(15), fill=(90, 90, 90))
        if ativo:
            d.rectangle([x + 108, 184, x + 202, 212], outline=(10, 122, 51), width=3)
            d.text((x + 114, 189), "MENOR!", font=BOLD(16), fill=(10, 122, 51))
    d.text((74, 336), f"Cesta: melhor loja única {cesta[0]} — {cesta[1]}", font=BOLD(19), fill=(25, 25, 25))
    d.text((74, 364), f"Mix item a item ({mix[0]}): {mix[1]}", font=SANS(17), fill=(25, 25, 25))
    # código de barras
    x = 74
    larguras = [3, 1, 2, 1, 4, 1, 2, 3, 1, 2, 1, 4, 2, 1, 3, 1, 2, 2, 1, 3]
    for i, w in enumerate(larguras * 3):
        if i % 2 == 0:
            d.rectangle([x, 398, x + w * 2, 424], fill=(25, 25, 25))
        x += w * 2 + 3
    d.text((560, 402), "5 4 1 0 · 127.0.0.1", font=MONO(16), fill=(25, 25, 25))
    return img


def main():
    grupos, cesta, mix = ler_demo()
    # ordem alfabética da demo: arroz, azeite, café primeiro
    cena(grupos, cesta, mix, 0).save(RAIZ / "assets" / "print.png")
    quadros = [cena(grupos, cesta, mix, q) for q in range(12)]
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
