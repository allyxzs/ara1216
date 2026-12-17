#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the real UI: dark rose dashboard, diagnostic route whose nodes pulse
with the bottleneck score of each demo stage, ranking bars and KPI cards.
Demo scores: Picking 38.5, Packing 55.0, Loading dock 71.0, Line-haul 36.0,
Last mile 78.5 (critical).
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = (251, 113, 133)  # #fb7185
STAGES = [  # flow order, score, severity colour
    ("Picking", 38.5, (250, 204, 21)),
    ("Packing", 55.0, (249, 115, 22)),
    ("Loading dock", 71.0, (249, 115, 22)),
    ("Line-haul", 36.0, (250, 204, 21)),
    ("Last mile", 78.5, ACCENT),
]
RANKING = sorted(STAGES, key=lambda s: -s[1])


def font(size, bold=False):
    path = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (22, 10, 16))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(22 + int(14 * y / H), 10 + int(4 * y / H), 16 + int(10 * y / H)))
    d.ellipse([760, -260, 1320, 300], fill=ACCENT + (52,))
    d.ellipse([-220, 460, 340, 920], fill=(244, 63, 94, 40))
    # header pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18), outline=ACCENT + (110,))
    d.text((72, 50), "ARA 1216 · Logistics Consultant", font=font(26, True), fill=(255, 241, 242))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=ACCENT if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(42, 6, 13) if i == 0 else (254, 205, 211))
    d.text((52, 118), "Diagnostic route — where the flow chokes", font=font(30, True), fill=(255, 241, 242))
    # hero route panel
    d.rounded_rectangle([48, 180, 1152, 470], 32, fill=(255, 255, 255, 14), outline=ACCENT + (90,), width=2)
    xs = [170, 385, 600, 815, 1030]
    cy = 300
    for x in range(90, 1110, 34):  # dashed route line
        d.line([(x, cy), (x + 18, cy)], fill=ACCENT + (150,), width=5)
    for (name, score, col), x in zip(STAGES, xs):
        r = 26 + score * 0.34
        ring = r + 10 + 12 * ((t + score / 100) % 1.0)
        alpha = int(170 * (1 - ((t + score / 100) % 1.0)))
        d.ellipse([x - ring, cy - ring, x + ring, cy + ring], outline=col + (alpha,), width=4)
        d.ellipse([x - r, cy - r, x + r, cy + r], fill=col)
        label = f"{score:.0f}"
        tw = d.textlength(label, font=font(26, True))
        d.text((x - tw / 2, cy - 16), label, font=font(26, True), fill=(42, 6, 13))
        tw = d.textlength(name, font=font(21, True))
        d.text((x - tw / 2, cy + 78), name, font=font(21, True), fill=(255, 241, 242))
    # KPI cards
    cards = [("WORST STAGE", "Last mile 78.5"), ("TOTAL WAITING", "36.3 h"),
             ("POTENTIAL SAVING", "10.99 h"), ("CRITICAL + HIGH", "3 / 5")]
    for i, (lab, val) in enumerate(cards):
        x = 48 + i * 282
        d.rounded_rectangle([x, 500, x + 262, 612], 26, fill=(255, 255, 255, 16), outline=ACCENT + (80,))
        d.text((x + 22, 520), lab, font=font(17, True), fill=ACCENT)
        d.text((x + 22, 550), val, font=font(28, True), fill=(255, 255, 255))
    # ranking strip
    y = 648
    d.text((52, y), "BOTTLENECK RANKING", font=font(17, True), fill=ACCENT)
    for i, (name, score, col) in enumerate(RANKING):
        x = 330 + i * 168
        w = 140 * score / 100 * (0.9 + 0.1 * math.sin(t * 6.28 + i))
        d.rounded_rectangle([x, y, x + 140, y + 20], 10, fill=(255, 255, 255, 30))
        d.rounded_rectangle([x, y, x + w, y + 20], 10, fill=col)
        d.text((x, y + 28), name, font=font(15), fill=(254, 205, 211))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
