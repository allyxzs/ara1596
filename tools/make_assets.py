#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, offline, deterministic).

Rich render faithful to the real UI: same dark glass panel, accent colour,
hero motif and the exact numbers/items of the offline demo.
"""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 1200, 675
BG = (7, 11, 20); PANEL = (17, 24, 39); CARD = (255, 255, 255)
INK = (241, 245, 249); MUT = (148, 163, 184); LINE = (255, 255, 255)
def rgb(h): return tuple(int(h[i:i+2], 16) for i in (1, 3, 5))
def font(sz, bold=True):
    names = ("DejaVuSans-Bold.ttf", "DejaVuSans.ttf") if bold else ("DejaVuSans.ttf", "DejaVuSans-Bold.ttf")
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/truetype/liberation/"):
        for name in names:
            p = base + name
            if os.path.exists(p): return ImageFont.truetype(p, sz)
    return ImageFont.load_default()
def canvas(accent):
    im = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(im, "RGBA"); ac = rgb(accent)
    d.ellipse([-260, -300, 620, 300], fill=ac + (52,))
    d.ellipse([W - 420, H - 260, W + 260, H + 320], fill=ac + (30,))
    d.rounded_rectangle([34, 28, W - 34, H - 28], 30, fill=PANEL + (235,), outline=(255, 255, 255, 48), width=2)
    return im, d, ac
def header(d, ac, n, motif, name, tagline):
    d.rounded_rectangle([64, 52, 64 + 30 + len(motif) * 11 + 92, 94], 21, fill=(255, 255, 255, 20), outline=(255, 255, 255, 60), width=1)
    d.text((84, 62), f"ARA {n} \u00b7 {motif}", fill=INK, font=font(19))
    x = W - 64
    for lab in ("ES", "PT", "EN"):
        x -= 58
        on = lab == "EN"
        d.rounded_rectangle([x, 52, x + 50, 94], 21, fill=ac if on else (255, 255, 255, 22))
        d.text((x + 11, 62), lab, fill=(17, 24, 39) if on else INK, font=font(18))
    d.text((64, 108), name, fill=INK, font=font(42))
    d.text((64, 160), tagline, fill=MUT, font=font(21, False))
def footer(d, ac, n):
    d.text((64, H - 62), f"EN / PT / ES   \u00b7   127.0.0.1:{n}0   \u00b7   local & private   \u00b7   offline demo", fill=ac, font=font(18))
def card(d, box, ac=None, fill=18):
    d.rounded_rectangle(box, 20, fill=(255, 255, 255, fill), outline=(255, 255, 255, 42), width=1)
    if ac: d.rounded_rectangle([box[0], box[1], box[0] + 7, box[3]], 3, fill=ac)
def metric(d, x, y, w, value, label, ac):
    card(d, [x, y, x + w, y + 92])
    d.text((x + 20, y + 12), str(value), fill=ac, font=font(36 if len(str(value)) <= 6 else 25))
    d.text((x + 20, y + 56), label, fill=MUT, font=font(16, False))
def bar(d, x, y, w, frac, ac, h=12):
    d.rounded_rectangle([x, y, x + w, y + h], h // 2, fill=(255, 255, 255, 28))
    if frac > 0: d.rounded_rectangle([x, y, x + max(h, int(w * min(1.0, frac))), y + h], h // 2, fill=ac)
def reveal(frac, n): return max(1, math.ceil(frac * n))
def save(frame):
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame((i + 1) / 12).resize((960, 540)) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=160, loop=0)
    print("assets ok")

ACCENT = "#fde68a"
# Real demo output: 18 terms, query "contract" -> 1 match, category counts below.
CATS = [("procedure", 6), ("civil", 4), ("courts", 2), ("disputes", 2),
        ("sources", 2), ("family", 1), ("rights", 1)]
LANGS = [("EN", "contract", "A binding agreement between parties."),
         ("PT", "contrato", "Acordo vinculante entre partes."),
         ("ES", "contrato", "Acuerdo vinculante entre partes.")]
def frame(frac):
    im, d, ac = canvas(ACCENT)
    header(d, ac, 1596, "glossary law cards", "Legal Glossary Trilingual",
           "Legal words, clear in three languages.")
    # search pill + hero numbers
    d.rounded_rectangle([64, 206, 560, 262], 28, fill=(255, 255, 255, 22), outline=ac + (220,), width=2)
    d.ellipse([88, 222, 112, 246], outline=ac, width=4); d.line([108, 242, 124, 258], fill=ac, width=4)
    d.text((140, 220), "contract", fill=INK, font=font(26))
    d.text((470, 222), "EN", fill=ac, font=font(20))
    metric(d, 592, 198, 168, 18, "terms total", ac)
    metric(d, 776, 198, 168, 1, "match", ac)
    metric(d, 960, 198, 176, 7, "categories", ac)
    # trilingual law cards (top border like .card in the UI)
    for i, (lab, term, defn) in enumerate(LANGS):
        if i >= reveal(frac, 3): break
        x = 64 + i * 196
        card(d, [x, 292, x + 184, 470])
        d.rounded_rectangle([x, 292, x + 184, 300], 4, fill=ac)
        d.rounded_rectangle([x + 20, 316, x + 76, 350], 17, fill=ac)
        d.text((x + 34, 323), lab, fill=(17, 24, 39), font=font(18))
        d.text((x + 20, 364), term, fill=INK, font=font(27))
        words, line, ly = defn.split(), "", 404
        for w_ in words:
            if d.textlength(line + " " + w_, font=font(15, False)) > 146 and line:
                d.text((x + 20, ly), line, fill=MUT, font=font(15, False)); ly += 19; line = w_
            else: line = (line + " " + w_).strip()
        d.text((x + 20, ly), line, fill=MUT, font=font(15, False))
    d.text((64, 492), "civil \u00b7 binding agreement", fill=ac, font=font(18))
    # category bars (right)
    card(d, [668, 292, 1136, 576])
    d.text((692, 310), "Terms by category", fill=INK, font=font(20))
    for i, (lab, v) in enumerate(CATS):
        if i >= reveal(frac, len(CATS)): break
        y = 348 + i * 32
        d.text((692, y), lab, fill=MUT, font=font(16, False))
        bar(d, 800, y + 3, 240, v / 6 * frac, ac, 13)
        d.text((1056, y), str(v), fill=ac, font=font(17))
    footer(d, ac, 1596)
    return im
if __name__ == "__main__": save(frame)
