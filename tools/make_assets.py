#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, deterministic): mat position map."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#4ade80"; TITLE = 'Brazilian Jiu-Jitsu Planner'
SUB = 'Positions, guards and a game plan on one mat.'; N = "1760"
def rgb(h): return tuple(int(h[i:i+2], 16) for i in (1, 3, 5))
A = rgb(ACCENT); BG = rgb("#07130c"); CARD = rgb("#0d2618"); TXT = rgb("#ecfdf5"); MUT = rgb("#a7c9b2")
def font(s, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, s) if os.path.exists(p) else ImageFont.load_default()
VALS = [5, 7, 6, 6, 7, 8, 9, 7]
CARDS = [('Positions', '9'), ('Minutes Used', '60'), ('Escapes', '3')]
def frame(t=1.0):
    W, H = 1200, 750; im = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(im, "RGBA")
    for i in range(28):
        d.ellipse([-220+i*6, -260+i*4, 300-i*2, 250-i*2], fill=A+(7,))
    d.rounded_rectangle([48, 44, W-48, H-44], 32, fill=CARD+(238,), outline=A+(120,), width=2)
    d.text((88, 78), f"ARA {N}", font=font(26, True), fill=A)
    d.text((88, 116), TITLE, font=font(50, True), fill=TXT)
    d.text((88, 184), SUB, font=font(24), fill=MUT)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = W-330+i*78; d.rounded_rectangle([x, 78, x+62, 118], 20, fill=A+(255,) if i == 0 else (40, 40, 48, 255))
        d.text((x+16, 87), lab, font=font(20, True), fill=rgb("#052e1f") if i == 0 else TXT)
    d.rounded_rectangle([96, 252, W-96, 562], 24, fill=(255,255,255,8), outline=A+(150,), width=3)
    for gx in range(1,6): d.line([96+gx*(W-192)//6, 252, 96+gx*(W-192)//6, 562], fill=A+(45,), width=2)
    for gy in range(1,4): d.line([96, 252+gy*310//4, W-96, 252+gy*310//4], fill=A+(45,), width=2)
    shown = max(2, int(round(len(VALS)*t)))
    pts = [(150+i*(W-300)/(len(VALS)-1), 500-190*VALS[i]/max(VALS)) for i in range(shown)]
    if len(pts) > 1: d.line(pts, fill=A+(190,), width=6, joint="curve")
    for i,(x,y) in enumerate(pts):
        r = 16+16*VALS[i]/max(VALS); d.ellipse([x-r,y-r,x+r,y+r], fill=BG, outline=A, width=4)
        d.text((x-7,y-13), str(i+1), font=font(24, True), fill=TXT)

    for i, (lab, val) in enumerate(CARDS):
        x = 88+i*348; d.rounded_rectangle([x, 612, x+316, 690], 20, fill=BG, outline=A+(110,))
        d.text((x+22, 626), lab, font=font(19), fill=MUT); d.text((x+22, 650), val, font=font(32, True), fill=TXT)
    return im
if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(0.15+0.85*i/11) for i in range(12)] + [frame(1.0)]*4
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
