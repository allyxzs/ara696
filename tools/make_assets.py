#!/usr/bin/env python3
"""Desenha logo.svg, print.png e demo.gif do ARA 696 (bolo de aniversário
com velas e cartões ao redor) usando só PIL."""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
os.makedirs(ASSETS, exist_ok=True)

LOGO = """<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240">
<rect width="240" height="240" rx="36" fill="#fdf3e3"/>
<rect x="96" y="34" width="14" height="46" rx="4" fill="#f2b8c6"/>
<rect x="130" y="34" width="14" height="46" rx="4" fill="#a8d8ea"/>
<ellipse cx="103" cy="26" rx="8" ry="13" fill="#f2b13c"/>
<ellipse cx="137" cy="26" rx="8" ry="13" fill="#f2b13c"/>
<rect x="62" y="80" width="116" height="26" rx="13" fill="#fff7ee"/>
<rect x="62" y="102" width="116" height="34" fill="#8a4b2a"/>
<rect x="48" y="136" width="144" height="40" rx="8" fill="#c94f6d"/>
<ellipse cx="120" cy="188" rx="96" ry="12" fill="#d9c6a5"/>
<text x="120" y="228" text-anchor="middle" font-family="Georgia,serif" font-size="26" fill="#5b3a1e">ARA 696</text>
</svg>
"""


def fonte(tam):
    for caminho in ("/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
                    "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"):
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tam)
    return ImageFont.load_default()


def cartao(d, x, y, titulo, cor):
    d.rounded_rectangle([x + 4, y + 5, x + 264, y + 145], 8, fill="#e3d3b5")
    d.rounded_rectangle([x, y, x + 260, y + 140], 8, fill="#fffdf6")
    d.rectangle([x, y, x + 260, y + 16], fill=cor)
    d.text((x + 16, y + 28), titulo, font=fonte(21), fill="#5b3a1e")
    for i in range(3):
        d.rectangle([x + 16, y + 66 + i * 22, x + 230 - i * 34, y + 75 + i * 22],
                    fill="#dcc9a4")


def cena(fase):
    """fase 0..5: velas acendem uma a uma; no fim, confetes de papel."""
    img = Image.new("RGB", (1200, 700), "#fdf3e3")
    d = ImageDraw.Draw(img)
    d.text((36, 26), "ARA 696 · Automações Sociais", font=fonte(36), fill="#5b3a1e")
    d.text((36, 72), "aniversários, mensagens e encontros nunca esquecidos",
           font=fonte(22), fill="#9a7a55")
    cartao(d, 36, 170, "Dona Cida — HOJE", "#c94f6d")
    cartao(d, 36, 350, "Rafael — em 3 dias", "#2e7fb8")
    cartao(d, 904, 170, "Beatriz — 25/12", "#3e9c5f")
    cartao(d, 904, 350, "Churrasco 20/12", "#e07b39")
    cx = 600
    for i in range(5):
        x = cx - 150 + i * 75
        if i < fase:
            d.ellipse([x - 13, 128, x + 13, 172], fill="#f2b13c")
            d.ellipse([x - 6, 140, x + 6, 166], fill="#fff3b0")
        d.rectangle([x - 2, 172, x + 2, 186], fill="#5b3a1e")
        d.rounded_rectangle([x - 11, 186, x + 11, 262], 5, fill="#f2b8c6")
        for j in range(4):
            d.line([x - 11, 196 + j * 18, x + 11, 208 + j * 18], fill="#ffffff", width=6)
    d.rounded_rectangle([cx - 190, 262, cx + 190, 316], 26, fill="#fff7ee")
    for x in (cx - 140, cx - 40, cx + 70, cx + 150):
        d.rounded_rectangle([x, 296, x + 20, 336], 9, fill="#fff7ee")
    d.rectangle([cx - 190, 312, cx + 190, 396], fill="#8a4b2a")
    d.rectangle([cx - 215, 396, cx + 215, 478], fill="#c94f6d")
    d.rounded_rectangle([cx - 240, 478, cx + 240, 568], 14, fill="#e8a13c")
    d.ellipse([cx - 280, 566, cx + 280, 600], fill="#d9c6a5")
    if fase >= 5:
        cores = ["#c94f6d", "#2e7fb8", "#3e9c5f", "#e07b39", "#6b5b95"]
        for i in range(48):
            x = 330 + (i * 137) % 540
            y = 110 + (i * 89) % 300
            d.rectangle([x, y, x + 12, y + 6], fill=cores[i % len(cores)])
    return img


def main():
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(LOGO)
    cena(5).save(os.path.join(ASSETS, "print.png"))
    quadros = [cena(f) for f in range(6)]
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:] + [quadros[-1]] * 2,
                    duration=650, loop=0)
    print("assets do ara696 gerados")


if __name__ == "__main__":
    main()
