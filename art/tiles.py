"""Paints all pictures of the game: assets/tiles.png and the icons of the web version.
Run from anywhere: python3 art/tiles.py

A cell is 16x16, the game shows it twice as large. Below the row of cells lies one of large
pictures, 32x28 each, for what is higher than a tile. The order of both is that of the
constants in pictures.go. The land itself is painted by the game, see terrain.go. Everything is painted by rules with a fixed seed, so it always looks the same.
"""
import os, random
from PIL import Image, ImageDraw

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..')
N = 16
W, H = 32, 28
INK = (24, 20, 37)


def cell(ground=(0, 0, 0, 0)):
    im = Image.new('RGBA', (N, N), ground)
    return im, ImageDraw.Draw(im)


def seed():
    im, d = cell()
    d.ellipse((5, 6, 10, 12), (196, 142, 72), INK)
    d.line((7, 7, 7, 9), (240, 204, 130))
    return im


def sprout():
    im, d = cell()
    d.line((8, 14, 8, 8), (46, 92, 44), 2)
    d.ellipse((2, 5, 8, 9), (150, 214, 84), INK)
    d.ellipse((8, 3, 14, 8), (176, 230, 104), INK)
    return im


def stone():
    im, d = cell()
    d.polygon([(2, 13), (3, 7), (7, 4), (12, 5), (14, 10), (13, 13)], (170, 170, 182), INK)
    d.line((5, 7, 8, 6), (220, 220, 228))
    return im


def ore():
    im = stone()
    d = ImageDraw.Draw(im)
    for x, y in ((5, 9), (9, 7), (11, 10), (7, 11)):
        d.rectangle((x, y, x + 1, y + 1), (250, 176, 62))
    return im


def fire(phase):
    im, d = cell()
    lean = phase * 2 - 1
    d.polygon([(2, 14), (3, 7), (5, 9), (8 + lean, 0), (11, 8), (13, 5), (14, 14)], (214, 62, 40), INK)
    d.polygon([(5, 14), (6, 9), (8 + lean, 5), (11, 10), (11, 14)], (250, 146, 48))
    d.polygon([(7, 14), (8, 10), (9, 14)], (255, 232, 140))
    return im


def water():
    im, d = cell()
    d.polygon([(8, 1), (3, 8), (3, 11), (6, 14), (10, 14), (13, 11), (13, 8)], (72, 144, 226), INK)
    d.line((6, 8, 6, 10), (190, 226, 255), 2)
    return im


def earth():
    im, d = cell()
    d.polygon([(1, 14), (7, 3), (10, 8), (12, 6), (15, 14)], (138, 96, 62), INK)
    d.polygon([(7, 4), (4, 9), (8, 8), (9, 8)], (206, 168, 116))
    return im


def air():
    im, d = cell()
    for y, end in ((5, 12), (9, 14), (13, 9)):
        d.line((1, y, end, y), INK, 3)
        d.arc((end - 3, y - 4, end + 1, y), 200, 90, INK, 3)
    for y, end in ((5, 12), (9, 14), (13, 9)):
        d.line((1, y, end, y), (226, 240, 246))
        d.arc((end - 3, y - 4, end + 1, y), 200, 90, (226, 240, 246))
    return im


def soil():
    im, d = cell()
    d.polygon([(1, 13), (4, 7), (8, 5), (12, 7), (15, 13)], (104, 66, 44), INK)
    d.point([(5, 9), (8, 7), (10, 10), (7, 11), (12, 11)], (160, 110, 74))
    d.line((8, 5, 8, 2), (120, 196, 84))
    return im


def spring():
    im, d = cell()
    d.ellipse((1, 4, 14, 14), (150, 150, 164), INK)
    d.ellipse((3, 6, 12, 12), (72, 144, 226), (94, 94, 110))
    d.line((6, 9, 9, 9), (190, 226, 255))
    return im


def fruit(places):
    im, d = cell()
    for x, y in places:
        d.ellipse((x - 1, y - 1, x + 3, y + 3), (232, 66, 62), INK)
        d.point((x + 1, y), (255, 190, 140))
    return im


def person(step, small=False):
    """One of the golem shapers: ocher robe, turquoise belt."""
    im, d = cell()
    top = 7 if small else 3
    d.rectangle((6, 13, 7, 15 - step), INK)
    d.rectangle((9, 13, 10, 14 + step), INK)
    d.polygon([(7, top + 4), (9, top + 4), (12, 13), (4, 13)], (222, 156, 62), INK)
    d.line((6, 11, 10, 11), (52, 190, 178))
    d.ellipse((5, top - 1, 11, top + 5), (236, 190, 146), INK)
    d.line((6, top, 10, top), (92, 56, 44), 2)
    return im


def sign(kind):
    """A thought above a head."""
    im, d = cell()
    d.ellipse((1, 0, 14, 12), (250, 244, 228), INK)
    d.polygon([(6, 12), (10, 12), (8, 15)], (250, 244, 228))
    if kind == 'water':
        d.polygon([(8, 2), (5, 7), (6, 10), (9, 10), (10, 7)], (50, 118, 210))
    elif kind == 'fruit':
        d.ellipse((5, 4, 10, 9), (222, 52, 52))
        d.line((8, 4, 9, 2), (46, 92, 44))
    elif kind == 'look':
        d.ellipse((3, 3, 12, 9), (52, 190, 178))
        d.rectangle((7, 5, 8, 7), INK)
    elif kind == 'heart':
        d.polygon([(4, 5), (11, 5), (8, 10), (7, 10)], (232, 66, 92))
        d.rectangle((4, 3, 6, 5), (232, 66, 92))
        d.rectangle((9, 3, 11, 5), (232, 66, 92))
    elif kind == 'flee':
        d.rectangle((7, 2, 8, 7), (204, 40, 40))
        d.rectangle((7, 9, 8, 10), (204, 40, 40))
    return im


def robot(step):
    """Square, steel gray and signal orange, the opposite of the round people."""
    im, d = cell()
    d.rectangle((3, 12, 6, 15 - step), (84, 90, 108), INK)
    d.rectangle((9, 12, 12, 14 + step), (84, 90, 108), INK)
    d.rectangle((2, 5, 13, 12), (150, 156, 172), INK)
    d.rectangle((4, 1, 11, 6), (112, 118, 134), INK)
    d.rectangle((5, 3, 10, 4), (255, 122, 38))
    d.rectangle((6, 8, 9, 10), (242, 122, 38))
    return im


def golem(step, body, light, dark, eyes):
    """Round and heavy, with a warm glow: made by hands."""
    im, d = cell()
    d.ellipse((3, 11, 7, 15 - step), dark, INK)
    d.ellipse((8, 11, 12, 14 + step), dark, INK)
    d.ellipse((0, 5 + step, 4, 12), dark, INK)
    d.ellipse((11, 6 - step, 15, 12), dark, INK)
    d.ellipse((2, 2, 13, 13), body, INK)
    d.arc((4, 3, 11, 10), 190, 280, light)
    d.point([(5, 6), (6, 6), (9, 6), (10, 6)], eyes)
    d.point([(7, 9), (8, 9), (7, 10), (8, 10)], (255, 190, 84))
    return im


def site():
    im, d = cell()
    d.polygon([(1, 13), (4, 9), (12, 9), (15, 13)], (104, 66, 44), INK)
    d.line((3, 13, 3, 3), INK, 3)
    d.line((12, 13, 12, 3), INK, 3)
    d.line((3, 12, 3, 4), (190, 136, 84))
    d.line((12, 12, 12, 4), (190, 136, 84))
    d.line((2, 6, 13, 6), (190, 136, 84))
    d.rectangle((6, 9, 9, 11), (170, 170, 182), INK)
    return im


def orc(step):
    im, d = cell()
    d.rectangle((5, 12, 7, 15 - step), (58, 84, 48), INK)
    d.rectangle((9, 12, 11, 14 + step), (58, 84, 48), INK)
    d.rectangle((3, 7, 12, 12), (112, 70, 52), INK)
    d.line((4, 10, 11, 10), (196, 160, 226))
    d.ellipse((3, 1, 12, 8), (106, 148, 74), INK)
    d.point([(6, 4), (9, 4)], (255, 90, 70))
    d.point([(6, 7), (9, 7)], (250, 244, 228))
    d.line((14, 3 + step, 14, 13), INK, 2)
    d.rectangle((13, 2 + step, 15, 5 + step), (170, 170, 182), INK)
    return im


def wolf(step):
    im, d = cell()
    d.rectangle((3, 11, 4, 14 - step), INK)
    d.rectangle((6, 11, 7, 14), INK)
    d.rectangle((10, 11, 11, 14 - step), INK)
    d.ellipse((1, 6, 12, 12), (120, 122, 138), INK)
    d.line((0, 5, 2, 8), (120, 122, 138), 2)
    d.polygon([(9, 9), (10, 3), (12, 5), (15, 8), (15, 10), (11, 11)], (142, 144, 160), INK)
    d.line((3, 7, 9, 7), (170, 172, 188))
    d.point((12, 7), (255, 214, 90))
    return im


def pointer(color):
    im, d = cell()
    d.ellipse((1, 1, 14, 14), color, INK)
    return im


def shadow():
    im, d = cell()
    d.ellipse((1, 5, 14, 11), INK + (56,))
    d.ellipse((3, 6, 12, 10), INK + (96,))
    return im


def large():
    im = Image.new('RGBA', (W, H))
    return im, ImageDraw.Draw(im)


def tree(kind):
    """A round crown out of balls of leaves, light at the upper left."""
    im, d = large()
    rnd = random.Random(kind)
    d.polygon([(14, 17), (18, 17), (18, 25), (20, 27), (12, 27), (14, 25)], (112, 70, 44), INK)
    d.line((15, 19, 15, 25), (150, 98, 62))
    balls = [(16, 8, 7), (10, 12, 6), (22, 12, 6), (16, 14, 7)] if kind == 1 else [(14, 7, 6), (20, 9, 6), (11, 13, 6), (19, 15, 6), (24, 14, 4)]
    for x, y, r in balls:
        d.ellipse((x - r - 1, y - r - 1, x + r + 1, y + r + 1), INK)
    for x, y, r in balls:
        d.ellipse((x - r, y - r, x + r, y + r), (36, 94, 58))
    for x, y, r in balls:
        d.ellipse((x - r, y - r, x + r - 3, y + r - 4), (58, 132, 70))
    for x, y, r in balls:
        d.ellipse((x - r + 1, y - r, x + r - 6, y - 1), (96, 170, 82))
        for _ in range(4):
            d.point((x + rnd.randint(-r + 2, r - 3), y + rnd.randint(-r + 2, r - 3)), (146, 206, 102))
    return im


def fir():
    im, d = large()
    d.rectangle((14, 22, 17, 27), (96, 60, 42), INK)
    for top, low, half in ((12, 24, 9), (6, 18, 7), (0, 11, 5)):
        d.polygon([(16, top), (16 + half, low), (16 - half, low)], (32, 84, 66), INK)
        d.polygon([(15, top + 2), (16, low - 2), (17 - half, low - 1)], (58, 126, 84))
    return im


def tent(d, x, y, half, high):
    d.polygon([(x, y - high), (x - half, y), (x + half, y)], (190, 124, 52), INK)
    d.polygon([(x, y - high + 1), (x - half + 1, y - 1), (x - 1, y - 1)], (232, 172, 78))
    d.line((x - half * 5 // 8, y - high * 3 // 8, x + half * 5 // 8, y - high * 3 // 8), (52, 190, 178))
    d.polygon([(x, y - high * 5 // 8), (x - half // 3, y), (x + half // 3, y)], (92, 56, 44))
    d.line((x, y - high, x, y - high - 2), INK)


def camp():
    im, d = large()
    tent(d, 8, 19, 7, 13)
    tent(d, 25, 18, 6, 11)
    tent(d, 17, 26, 9, 17)
    return im


def hut():
    im, d = large()
    d.rectangle((8, 16, 24, 26), (170, 162, 158), INK)
    for x, y in ((10, 18), (20, 17), (11, 23), (21, 22), (22, 25)):
        d.line((x, y, x + 2, y), (128, 120, 128))
    d.polygon([(16, 4), (4, 18), (28, 18)], (190, 124, 52), INK)
    d.polygon([(16, 5), (5, 17), (14, 17)], (232, 172, 78))
    d.line((9, 13, 23, 13), (52, 190, 178))
    d.rectangle((14, 19, 18, 26), (92, 56, 44), INK)
    d.point((17, 23), (255, 214, 120))
    return im


def statue(size):
    """An open hand that holds a sprout: so the people picture their god."""
    im, d = large()
    top = 18 - 5 * size
    d.rectangle((9, 23, 23, 27), (150, 150, 164), INK)
    d.line((10, 24, 22, 24), (210, 210, 222))
    d.rectangle((13, top + 6, 19, 23), (170, 170, 182), INK)
    d.line((14, top + 7, 14, 22), (220, 220, 228))
    for x in (10, 13, 16, 19):
        d.rectangle((x, top + 1, x + 3, top + 7), (170, 170, 182), INK)
    d.line((16, top + 1, 16, top - 2), (120, 196, 84))
    d.line((14, top - 3, 18, top - 3), (150, 214, 84))
    if size > 1:
        d.line((10, 26, 22, 26), (250, 196, 80))
    if size > 2:
        d.line((14, 15, 18, 15), (84, 240, 226))
    return im


def cloud(body, light, dark):
    im, d = large()
    puffs = [(9, 16, 7), (17, 11, 9), (24, 16, 6), (16, 18, 7)]
    for x, y, r in puffs:
        d.ellipse((x - r, y - r, x + r, y + r), dark)
    for x, y, r in puffs:
        d.ellipse((x - r, y - r, x + r - 1, y + r - 3), body)
    for x, y, r in puffs[:3]:
        d.ellipse((x - r + 1, y - r + 1, x + r - 5, y - 1), light)
    return im


def den():
    im, d = large()
    d.polygon([(2, 27), (5, 14), (13, 7), (21, 8), (28, 16), (30, 27)], (112, 112, 126), INK)
    d.polygon([(6, 16), (13, 8), (18, 9), (10, 18)], (150, 150, 164))
    d.ellipse((9, 15, 23, 32), INK)
    d.rectangle((3, 27, 29, 27), INK)
    d.point([(13, 21), (15, 21), (18, 23), (20, 23)], (255, 214, 90))
    d.line((4, 25, 8, 26), (250, 244, 228))
    d.line((24, 26, 28, 24), (250, 244, 228))
    return im


def orc_camp():
    im, d = large()
    for x in range(1, 31, 4):
        d.polygon([(x, 27), (x, 17), (x + 1, 15), (x + 2, 17), (x + 2, 27)], (112, 70, 52), INK)
    d.polygon([(16, 3), (4, 22), (28, 22)], (92, 62, 104), INK)
    d.polygon([(16, 4), (5, 21), (14, 21)], (128, 88, 142))
    d.polygon([(16, 11), (12, 22), (20, 22)], INK)
    d.line((16, 3, 16, 0), INK)
    d.rectangle((17, 0, 22, 3), (196, 160, 226), INK)
    for x in range(1, 31, 4):
        d.polygon([(x, 27), (x, 23), (x + 1, 21), (x + 2, 23), (x + 2, 27)], (150, 98, 62), INK)
    return im


def fortress():
    im, d = large()
    d.rectangle((3, 11, 28, 27), (112, 118, 134), INK)
    d.line((4, 12, 27, 12), (176, 182, 198))
    for x in (2, 23):
        d.rectangle((x, 6, x + 6, 27), (150, 156, 172), INK)
        d.rectangle((x + 2, 10, x + 4, 12), (255, 122, 38))
        d.rectangle((x + 1, 3, x + 5, 6), (84, 90, 108), INK)
    d.rectangle((12, 2, 19, 13), (150, 156, 172), INK)
    d.rectangle((14, 5, 17, 8), (255, 122, 38), INK)
    d.rectangle((11, 17, 20, 27), INK)
    for y in (19, 22, 25):
        d.line((12, y, 19, y), (84, 90, 108))
    d.line((10, 15, 21, 15), (242, 122, 38))
    return im


def ruin():
    im, d = large()
    for x, top in ((6, 14), (13, 9), (22, 17)):
        d.rectangle((x, top, x + 4, 26), (170, 162, 158), INK)
        d.line((x + 1, top + 1, x + 1, 25), (212, 206, 196))
    d.rectangle((4, 6, 20, 9), (150, 142, 140), INK)
    d.polygon([(24, 27), (27, 23), (30, 27)], (128, 120, 128), INK)
    d.line((14, 13, 14, 18), (92, 150, 74))
    d.line((7, 18, 7, 21), (92, 150, 74))
    return im


def ship():
    im, d = large()
    d.polygon([(1, 17), (30, 15), (27, 25), (5, 25)], (112, 118, 134), INK)
    d.line((3, 18, 28, 16), (176, 182, 198))
    d.line((5, 23, 27, 23), (242, 122, 38))
    d.rectangle((8, 9, 21, 16), (150, 156, 172), INK)
    d.line((9, 10, 20, 10), (198, 204, 218))
    for x in (10, 14, 18):
        d.rectangle((x, 12, x + 1, 13), (255, 214, 120))
    d.rectangle((12, 1, 16, 9), (242, 122, 38), INK)
    d.line((13, 2, 13, 8), (255, 172, 96))
    d.rectangle((23, 11, 25, 15), (84, 90, 108), INK)
    return im


STONE = ((150, 150, 164), (210, 210, 222), (112, 112, 126), (84, 240, 226))
IRON = ((186, 116, 58), (250, 190, 110), (128, 78, 48), (84, 240, 226))

CELLS = [seed(), sprout(), stone(), ore(), fire(0), fire(1), water(), earth(), air(), soil(),
         spring(), fruit([(4, 7)]), fruit([(4, 7), (10, 3)]), person(0), person(1), person(0, True), person(1, True),
         sign('water'), sign('fruit'), sign('look'), sign('flee'),
         robot(0), robot(1), golem(0, *STONE), golem(1, *STONE), golem(0, *IRON), golem(1, *IRON), shadow(), sign('heart'), sign('none'), site(),
         orc(0), orc(1), wolf(0), wolf(1), pointer((250, 196, 80)), pointer((224, 74, 48)), pointer((72, 144, 226))]

BIG = [tree(1), tree(2), fir(), camp(), ship(), hut(), statue(1), statue(2), statue(3),
       cloud((214, 222, 236), (246, 250, 255), (160, 172, 198)), cloud((92, 94, 122), (128, 130, 158), (58, 56, 84)),
       den(), orc_camp(), fortress(), ruin()]


def paint():
    sheet = Image.new('RGBA', (N * len(CELLS), N + H))
    for i, c in enumerate(CELLS):
        sheet.paste(c, (i * N, 0))
    for i, c in enumerate(BIG):
        sheet.paste(c, (i * W, N))
    sheet.save(os.path.join(ROOT, 'assets', 'tiles.png'), optimize=True)


def icon(size, name, margin):
    """A sprout on a small meadow: the god creates only the beginning."""
    im = Image.new('RGBA', (24, 24), (44, 92, 158))
    d = ImageDraw.Draw(im)
    d.ellipse((margin, 13, 23 - margin, 23 - margin // 2), (92, 150, 74), INK)
    im.alpha_composite(sprout(), (4, 3))
    im.convert('RGB').resize((size, size), Image.NEAREST).save(os.path.join(ROOT, 'web', 'icons', name), optimize=True)


paint()
for size, name, margin in ((180, 'icon-180.png', 1), (192, 'icon-192.png', 1), (512, 'icon-512.png', 1), (576, 'icon-maskable.png', 4)):
    icon(size, name, margin)
