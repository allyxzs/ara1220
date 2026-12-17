#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark premium dashboard, mint-green neon, vertical
delivery timeline as hero component, KPI cards on the right.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#2ee6a8"
ACCENT2 = "#34d399"
AMBER = (251, 191, 36)
ROSE = (251, 113, 133)
MINT = (46, 230, 168)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


STOPS = [
    ("09:00", "D-101 · North", "ON TIME", MINT),
    ("09:30", "D-102 · Center", "LATE +0.75 h", ROSE),
    ("10:00", "D-103 · South", "ON TIME", MINT),
    ("11:00", "D-104 · East", "PENDING", AMBER),
    ("11:30", "D-105 · West", "LATE +1.00 h", ROSE),
    ("12:00", "D-106 · North", "FAILED", ROSE),
    ("13:00", "D-107 · South", "ON TIME", MINT),
]


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (5, 16, 11))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        r = int(5 + 8 * y / H); g = int(16 + 22 * y / H); b = int(11 + 14 * y / H)
        d.line([(0, y), (W, y)], fill=(r, g, b))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT) + (50,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT2) + (40,))
    # top bar pills
    d.rounded_rectangle([48, 36, 580, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1220 · Delivery Manager", font=font(26, True), fill=(230, 255, 244))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(3, 37, 26) if i == 0 else (210, 245, 228))
    d.text((52, 118), "Delivery timeline · % on time", font=font(30, True), fill=(235, 255, 246))
    # hero panel: vertical timeline
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255, 255, 255, 16), outline=(255, 255, 255, 50), width=2)
    rail_x, top, step = 130, 232, 64
    d.line([(rail_x, top), (rail_x, top + step * (len(STOPS) - 1))], fill=hx(ACCENT) + (160,), width=6)
    # animated progress along the rail
    prog_y = top + (step * (len(STOPS) - 1)) * t
    d.line([(rail_x, top), (rail_x, prog_y)], fill=(255, 255, 255, 230), width=6)
    active = min(len(STOPS) - 1, int(t * len(STOPS)))
    for i, (when, label, badge, col) in enumerate(STOPS):
        y = top + i * step
        r = 17 if i == active else 13
        d.ellipse([rail_x - r - 7, y - r - 7, rail_x + r + 7, y + r + 7], fill=col + (55,))
        d.ellipse([rail_x - r, y - r, rail_x + r, y + r], fill=col, outline=(255, 255, 255), width=3)
        card_fill = (255, 255, 255, 34) if i == active else (255, 255, 255, 16)
        d.rounded_rectangle([180, y - 26, 664, y + 26], 18, fill=card_fill, outline=(255, 255, 255, 40))
        d.text((202, y - 15), when, font=font(24, True), fill=hx(ACCENT))
        d.text((292, y - 13), label, font=font(22, True), fill=(240, 255, 248))
        tw = d.textlength(badge, font=font(17, True))
        d.rounded_rectangle([648 - tw - 28, y - 16, 648, y + 16], 16, fill=col + (70,))
        d.text((648 - tw - 14, y - 11), badge, font=font(17, True), fill=(255, 255, 255))
    # side KPI cards
    cards = [("% ON TIME", "57.1%"), ("DELIVERED", "7 / 10"), ("AVG DELAY", "0.32 h")]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
        d.text((762, y + 18), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((762, y + 48), val, font=font(38, True), fill=(255, 255, 255))
    # zone bar mini-card
    y = 576
    d.rounded_rectangle([732, y, 1152, y + 114], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((762, y + 16), "SOUTH · ON TIME", font=font(19, True), fill=hx(ACCENT))
    d.rounded_rectangle([762, y + 58, 1122, y + 84], 13, fill=(255, 255, 255, 35))
    d.rounded_rectangle([762, y + 58, 762 + int(360 * (0.55 + 0.45 * t)), y + 84], 13, fill=hx(ACCENT))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.45).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
