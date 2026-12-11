#!/usr/bin/env python3
"""Gera fontes/*.png, fontes/*.json e gerado.go. Rodar de novo ao trocar fonte, tamanho ou texto em chinês do idioma.go.

O Go da biblioteca padrão não desenha TrueType, então os glifos vão prontos, um conjunto por largura de tela.
"""
import json, sys, unicodedata
from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont
from tzlocal.windows_tz import win_tz

F = "/usr/share/fonts/truetype/google-fonts/ofl/"
ROBOTO, ANTON = F + "roboto/Roboto[wdth,wght].ttf", F + "anton/Anton-Regular.ttf"
TEXTO = "".join(map(chr, [*range(32, 127), *range(0xA1, 0x180), *map(ord, "–—‘’“”„•…€™−→←")]))
# nome: (arquivo, tamanho para tela de 1072 px, peso, caracteres)
ESTILOS = {
    "numero": (ANTON, 232, None, "0123456789"),
    "titulo": (ROBOTO, 62, 700, TEXTO),
    "dia": (ANTON, 62, None, "0123456789"),
    "texto": (ROBOTO, 45, 500, TEXTO),
    "forte": (ROBOTO, 45, 700, TEXTO),
    "miudo": (ROBOTO, 32, 500, TEXTO),
    "miudoforte": (ROBOTO, 32, 800, TEXTO),
}

for largura in (1072, 1236, 1264):
    glifos, imagens = {}, []
    for nome, (arq, tam, peso, chars) in ESTILOS.items():
        fonte = ImageFont.truetype(arq, round(tam * largura / 1072), layout_engine=ImageFont.Layout.BASIC)
        if peso:
            eixos = [a["name"].decode() if isinstance(a["name"], bytes) else a["name"] for a in fonte.get_variation_axes()]
            fonte.set_variation_by_axes([peso if "eight" in e else 87 for e in eixos])
        cmap = TTFont(arq).getBestCmap()
        algarismo = max(fonte.getlength(c) for c in "0123456789")
        sub, desc = fonte.getmetrics()
        tabela = {}
        for c in chars:
            if ord(c) not in cmap:
                continue
            x0, y0, x1, y1 = fonte.getbbox(c, anchor="ls")
            avanco = fonte.getlength(c)
            folga = 0
            if peso and c.isdigit():  # algarismos com a mesma largura, para as horas alinharem
                folga, avanco = round((algarismo - avanco) / 2), algarismo
            im = Image.new("L", (max(1, x1 - x0), max(1, y1 - y0)))
            ImageDraw.Draw(im).text((-x0, -y0), c, font=fonte, fill=255, anchor="ls")
            g = {"w": im.width, "h": im.height, "ox": x0 + folga, "oy": y0, "a": round(avanco, 2)}
            tabela[str(ord(c))] = g
            imagens.append((im, g))
        maiuscula = -fonte.getbbox("H" if ord("H") in cmap else "0", anchor="ls")[1]
        glifos[nome] = {"sobe": maiuscula, "glifos": tabela}
    imagens.sort(key=lambda t: -t[0].height)
    x = y = linha = 0
    for im, g in imagens:
        if x + im.width > 2048:
            x, y, linha = 0, y + linha + 1, 0
        g["x"], g["y"], linha = x, y, max(linha, im.height)
        x += im.width + 1
    atlas = Image.new("L", (2048, y + linha))
    for im, g in imagens:
        atlas.paste(im, (g["x"], g["y"]))
    atlas.save(f"fontes/{largura}.png", optimize=True)
    json.dump(glifos, open(f"fontes/{largura}.json", "w"), separators=(",", ":"))
    print(largura, atlas.size, file=sys.stderr)

# ---- Chinês ----
# Um conjunto só, no tamanho da tela de 1236 px, usado em todos os modelos. Os ideogramas são
# 90% do tamanho das letras, para ficarem da altura das maiúsculas. Ficam com 16 tons de cinza,
# que é o que a tela mostra, e o arquivo fica bem menor.
CJK = "/usr/share/fonts/opentype/noto/NotoSansCJK-{}.ttc"  # índice 2 = chinês simplificado
eh_cjk = lambda c: 0x3000 <= ord(c) <= 0x30FF or 0x4E00 <= ord(c) <= 0x9FFF or 0xFF00 <= ord(c) <= 0xFFEF
ui = {c for c in open("idioma.go", encoding="utf-8").read() if eh_cjk(c)}
comuns = set(ui)
for cod in ("gb2312", "big5"):  # GB2312 inteiro e o Big5 nível 1: os de uso comum, simplificados e tradicionais
    for a in range(0x81, 0xFF):
        for b in range(0x40, 0xFF):
            try:
                c = bytes([a, b]).decode(cod)
            except UnicodeDecodeError:
                continue
            if len(c) == 1 and 0x4E00 <= ord(c) <= 0x9FFF and (cod == "gb2312" or 0xA4 <= a <= 0xC6):
                comuns.add(c)
comuns |= {chr(c) for c in [*range(0x3000, 0x3040), *range(0x3041, 0x3097), *range(0x30A1, 0x30FB), *range(0xFF01, 0xFF5F), *range(0xFFE0, 0xFFE7)]}
cmap = TTFont(CJK.format("Medium"), fontNumber=2).getBestCmap()
CJK_ESTILOS = {"texto": ("Medium", comuns), "miudo": ("Medium", comuns),
               "forte": ("Bold", ui), "miudoforte": ("Bold", ui), "titulo": ("Bold", ui)}
glifos, imagens = {}, []
for nome, (peso, chars) in CJK_ESTILOS.items():
    fonte = ImageFont.truetype(CJK.format(peso), round(ESTILOS[nome][1] * 1236 / 1072 * 0.9), index=2)
    tabela = {}
    for c in sorted(chars):
        if ord(c) not in cmap:
            continue
        x0, y0, x1, y1 = fonte.getbbox(c, anchor="ls")
        im = Image.new("L", (max(1, x1 - x0), max(1, y1 - y0)))
        ImageDraw.Draw(im).text((-x0, -y0), c, font=fonte, fill=255, anchor="ls")
        im = im.point(lambda v: (v * 15 + 127) // 255 * 17)
        g = {"w": im.width, "h": im.height, "ox": x0, "oy": y0, "a": round(fonte.getlength(c), 2)}
        tabela[str(ord(c))] = g
        imagens.append((im, g))
    glifos[nome] = {"sobe": 0, "glifos": tabela}
imagens.sort(key=lambda t: -t[0].height)
x = y = linha = 0
for im, g in imagens:
    if x + im.width > 2048:
        x, y, linha = 0, y + linha + 1, 0
    g["x"], g["y"], linha = x, y, max(linha, im.height)
    x += im.width + 1
atlas = Image.new("L", (2048, y + linha))
for im, g in imagens:
    atlas.paste(im, (g["x"], g["y"]))
atlas.save("fontes/cjk.png", optimize=True)
json.dump(glifos, open("fontes/cjk.json", "w"), separators=(",", ":"))
print("cjk", atlas.size, {k: len(v["glifos"]) for k, v in glifos.items()}, file=sys.stderr)

# O iPhone manda acento separado da letra ("a" + "~"); aqui vira o caractere único que a fonte tem.
pares = {unicodedata.normalize("NFD", c): c for c in TEXTO if len(unicodedata.normalize("NFD", c)) == 2}
with open("gerado.go", "w") as s:
    s.write("// Gerado por gerar.py. Não editar.\n\npackage main\n\nvar acentos = map[string]string{\n")
    s.writelines(f"\t{json.dumps(k)}: {json.dumps(v)},\n" for k, v in sorted(pares.items()))
    s.write("}\n\n// Nomes de fuso que o Outlook usa.\nvar fusosWindows = map[string]string{\n")
    s.writelines(f"\t{json.dumps(k)}: {json.dumps(v)},\n" for k, v in sorted(win_tz.items()))
    s.write("}\n")
