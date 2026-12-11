#!/usr/bin/env python3
"""Monta as imagens do README a partir das telas que o próprio programa desenha.

Uso: IMAGENS_README=/tmp/telas go test -run ImagensReadme . && python3 imagens_readme.py /tmp/telas docs/images
"""
import sys
from pathlib import Path
from PIL import Image, ImageDraw, ImageFilter, ImageFont

telas, saida = Path(sys.argv[1]), Path(sys.argv[2])
saida.mkdir(parents=True, exist_ok=True)
F = "/usr/share/fonts/truetype/google-fonts/ofl/"
ROBOTO, CJK = F + "roboto/Roboto[wdth,wght].ttf", "/usr/share/fonts/opentype/noto/NotoSansCJK-Medium.ttc"
PAPEL, TINTA = (236, 233, 226), (36, 36, 38)


def fonte(tam, peso=500, cjk=False):
    if cjk:
        return ImageFont.truetype(CJK, tam, index=2)
    f = ImageFont.truetype(ROBOTO, tam)
    eixos = [a["name"].decode() if isinstance(a["name"], bytes) else a["name"] for a in f.get_variation_axes()]
    f.set_variation_by_axes([peso if "eight" in e else 100 for e in eixos])
    return f


def eink(arq):
    """Tons de cinza da tela passam para o papel levemente quente do e-ink."""
    im = Image.open(arq).convert("L")
    return Image.merge("RGB", [im.point(lambda v, c=c: round(TINTA[c] + (PAPEL[c] - TINTA[c]) * v / 255)) for c in range(3)])


def aparelho(tela, largura):  # devolve a imagem e onde fica a base do aparelho
    """Leitor genérico: moldura preta, borda de baixo mais larga, sem marca."""
    tela = tela.resize((largura, round(largura * tela.height / tela.width)), Image.LANCZOS)
    b, baixo = round(largura * 0.085), round(largura * 0.17)
    w, h = largura + 2 * b, tela.height + b + baixo
    corpo = Image.new("RGBA", (w, h))
    d = ImageDraw.Draw(corpo)
    r = round(largura * 0.07)
    d.rounded_rectangle((0, 0, w - 1, h - 1), r, fill=(30, 30, 32), outline=(70, 70, 74), width=max(2, w // 300))
    d.rounded_rectangle((b - 3, b - 3, b + largura + 2, b + tela.height + 2), 4, fill=(12, 12, 12))
    corpo.paste(tela, (b, b))
    return corpo


def sombra(img, raio, desloc, forca=0.38):
    s = Image.new("RGBA", (img.width + 4 * raio, img.height + 4 * raio + desloc))
    mascara = Image.new("L", s.size)
    mascara.paste(img.getchannel("A").point(lambda a: round(a * forca)), (2 * raio, 2 * raio + desloc))
    s.putalpha(mascara.filter(ImageFilter.GaussianBlur(raio)))
    s.paste(img, (2 * raio, 2 * raio), img)
    return s


def parede(w, h):
    fundo = Image.new("RGB", (w, h))
    d = ImageDraw.Draw(fundo)
    for y in range(h):
        k = y / h
        d.line([(0, y), (w, y)], fill=tuple(round(a + (b - a) * k) for a, b in zip((242, 237, 230), (226, 218, 207))))
    return fundo


def prateleira(fundo, x0, x1, y, alt):
    d = ImageDraw.Draw(fundo)
    camada = Image.new("RGBA", fundo.size)
    ImageDraw.Draw(camada).rectangle((x0 + 10, y + alt, x1 - 10, y + alt + 18), fill=(0, 0, 0, 60))
    fundo.paste(camada.filter(ImageFilter.GaussianBlur(14)), (0, 0), camada.filter(ImageFilter.GaussianBlur(14)))
    for i in range(alt):
        k = i / alt
        d.line([(x0, y + i), (x1, y + i)], fill=tuple(round(a + (b - a) * k) for a, b in zip((176, 138, 96), (132, 99, 66))))


# 1. Destaque: o Kindle numa prateleira da sala
fundo = parede(1600, 1030)
corpo = aparelho(eink(telas / "en-0.png"), 560)
dev = sombra(corpo, 36, 30)
x, y = (1600 - dev.width) // 2, -20
fundo.paste(dev, (x, y), dev)
base = y + 72 + corpo.height
prateleira(fundo, 1600 // 2 - 470, 1600 // 2 + 470, base - 6, 34)
fundo.save(saida / "hero.png", optimize=True)

# 2. Quatro idiomas
nomes = [("en", "English", False), ("pt", "Português", False), ("es", "Español", False), ("zh", "中文", True)]
fundo = parede(2200, 850)
d = ImageDraw.Draw(fundo)
for i, (id_, nome, cjk) in enumerate(nomes):
    dev = sombra(aparelho(eink(telas / f"{id_}-0.png"), 420), 24, 18)
    cx = 275 + i * 550
    fundo.paste(dev, (cx - dev.width // 2, 10), dev)
    f = fonte(46, 600, cjk)
    d.text((cx, 805), nome, font=f, fill=(60, 56, 52), anchor="ms")
fundo.save(saida / "languages.png", optimize=True)

# 3. Trocando de página: toque à direita três vezes, depois volta. O e-ink pisca ao trocar.
quadros, tempos = [], []
paginas = [eink(telas / f"en-{n}.png") for n in range(3)]
largura = 520


def quadro(tela, toque=None):
    fundo = parede(760, 1000)
    dev = sombra(aparelho(tela, largura), 24, 18)
    fundo.paste(dev, ((760 - dev.width) // 2, 10), dev)
    if toque:
        camada = Image.new("RGBA", fundo.size)
        cx, cy = toque
        ImageDraw.Draw(camada).ellipse((cx - 46, cy - 46, cx + 46, cy + 46), fill=(0, 146, 188, 110), outline=(0, 120, 160, 220), width=5)
        fundo.paste(camada, (0, 0), camada)
    return fundo.convert("P", palette=Image.ADAPTIVE, colors=128)


direita, esquerda = (590, 690), (170, 690)
sequencia = [(0, None, 1800), (0, direita, 450), (None, None, 90), (1, None, 1700), (1, direita, 450), (None, None, 90),
             (2, None, 1700), (2, esquerda, 450), (None, None, 90), (1, None, 900), (1, esquerda, 450), (None, None, 90), (0, None, 1200)]
for n, toque, ms in sequencia:
    tela = Image.new("RGB", paginas[0].size, TINTA) if n is None else paginas[n]
    quadros.append(quadro(tela, toque))
    tempos.append(ms)
quadros[0].save(saida / "paging.gif", save_all=True, append_images=quadros[1:], duration=tempos, loop=0, optimize=True)

# 4. Prévia para redes sociais (Settings > Social preview no GitHub), 1280x640
fundo = parede(1280, 640)
dev = sombra(aparelho(eink(telas / "en-0.png"), 330), 26, 20)
fundo.paste(dev, (1280 - dev.width - 40, -12), dev)
d = ImageDraw.Draw(fundo)
d.text((78, 250), "InkMural", font=fonte(104, 800), fill=(28, 28, 30), anchor="ls")
d.text((82, 322), "Your family's calendars on a Kindle", font=fonte(40, 500), fill=(70, 66, 62), anchor="ls")
d.text((82, 372), "Paperwhite, hanging on the wall.", font=fonte(40, 500), fill=(70, 66, 62), anchor="ls")
d.text((82, 452), "No server. No Raspberry Pi. No browser.", font=fonte(32, 700), fill=(0, 120, 160), anchor="ls")
d.text((82, 500), "Google Calendar · iCal · 4 languages", font=fonte(30, 500), fill=(110, 104, 98), anchor="ls")
fundo.save(saida / "social-preview.png", optimize=True)

for p in sorted(saida.iterdir()):
    print(p.name, p.stat().st_size // 1024, "KB", Image.open(p).size)
