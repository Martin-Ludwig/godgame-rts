"""Paints all pictures of the game: assets/tiles.png and the icons of the web version.
Run from anywhere: python3 art/tiles.py

A cell is 16x16, the game shows it twice as large. The order is that of the constants in
pictures.go. Everything is painted by rules with a fixed seed, so it always looks the same.
"""
import os, random
from PIL import Image, ImageDraw

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..')
N = 16
INK = (24, 20, 37)


def cell(ground=(0, 0, 0, 0)):
    im = Image.new('RGBA', (N, N), ground)
    return im, ImageDraw.Draw(im)


def speckled(ground, dots, count, seed):
    im, d = cell(ground)
    rnd = random.Random(seed)
    for _ in range(count):
        x, y = rnd.randrange(N), rnd.randrange(N)
        d.point((x, y), rnd.choice(dots))
    return im


def sea(phase):
    im, d = cell((44, 92, 158))
    for x, y in ((1, 3), (9, 6), (4, 11), (11, 14)):
        x = (x + phase * 2) % 12
        d.line((x, y, x + 3, y), (86, 142, 200))
        d.point((x + 1, y - 1), (120, 176, 220))
    return im


def meadow(ground, blade, light, seed):
    im = speckled(ground, [blade], 14, seed)
    d = ImageDraw.Draw(im)
    rnd = random.Random(seed + 1)
    for _ in range(5):
        x, y = rnd.randrange(1, 15), rnd.randrange(2, 15)
        d.line((x, y, x, y - 1), light)
    return im


def rock():
    im = speckled((112, 112, 126), [(94, 94, 110), (134, 134, 148)], 26, 5)
    d = ImageDraw.Draw(im)
    d.polygon([(2, 12), (6, 3), (10, 12)], (140, 140, 154), None)
    d.polygon([(6, 3), (10, 12), (7, 12)], (90, 88, 106))
    d.polygon([(8, 14), (12, 7), (15, 14)], (132, 132, 146))
    d.polygon([(12, 7), (15, 14), (12, 14)], (84, 82, 100))
    return im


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


def tree():
    im, d = cell()
    d.rectangle((6, 10, 9, 15), (112, 70, 44), INK)
    d.ellipse((1, 0, 14, 12), (40, 104, 62), INK)
    d.ellipse((3, 1, 10, 7), (66, 142, 74))
    d.point([(5, 3), (7, 2), (11, 8), (4, 8), (8, 9)], (112, 186, 92))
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


def puddle():
    im, d = cell()
    d.ellipse((2, 6, 11, 13), (72, 134, 206))
    d.ellipse((7, 4, 14, 10), (72, 134, 206))
    d.line((5, 9, 8, 9), (170, 210, 246))
    return im


def fruit(places):
    im, d = cell()
    for x, y in places:
        d.rectangle((x, y, x + 2, y + 2), (232, 66, 62), INK)
        d.point((x + 1, y + 1), (255, 168, 120))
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


def camp():
    im, d = cell()
    d.polygon([(8, 1), (1, 14), (15, 14)], (222, 156, 62), INK)
    d.polygon([(8, 5), (5, 14), (11, 14)], (92, 56, 44))
    d.line((4, 9, 12, 9), (52, 190, 178))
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
    elif kind == 'flee':
        d.rectangle((7, 2, 8, 7), (204, 40, 40))
        d.rectangle((7, 9, 8, 10), (204, 40, 40))
    return im


def ship():
    im, d = cell()
    d.polygon([(0, 9), (15, 9), (13, 14), (3, 14)], (112, 118, 134), INK)
    d.rectangle((4, 5, 10, 9), (150, 156, 172), INK)
    d.rectangle((6, 1, 8, 5), (242, 122, 38), INK)
    d.point([(5, 7), (7, 7), (9, 7)], (255, 214, 120))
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


STONE = ((150, 150, 164), (210, 210, 222), (112, 112, 126), (84, 240, 226))
IRON = ((186, 116, 58), (250, 190, 110), (128, 78, 48), (84, 240, 226))

CELLS = [sea(0), sea(1), speckled((222, 196, 134), [(202, 172, 110), (238, 218, 164)], 24, 2),
         meadow((152, 158, 84), (134, 138, 70), (186, 186, 108), 3), meadow((92, 150, 74), (76, 130, 64), (134, 190, 92), 3),
         rock(), seed(), sprout(), tree(), stone(), ore(), fire(0), fire(1), water(), earth(), air(), soil(),
         spring(), puddle(), fruit([(4, 7)]), fruit([(4, 7), (9, 3)]), person(0), person(1), person(0, True), person(1, True), camp(),
         sign('water'), sign('fruit'), sign('look'), sign('flee'),
         ship(), robot(0), robot(1), golem(0, *STONE), golem(1, *STONE), golem(0, *IRON), golem(1, *IRON)]


def paint():
    sheet = Image.new('RGBA', (N * len(CELLS), N))
    for i, c in enumerate(CELLS):
        sheet.paste(c, (i * N, 0))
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
