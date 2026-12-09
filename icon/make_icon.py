import json, math, os
from PIL import Image, ImageDraw, ImageFont, ImageFilter

SS = 1024
FONT = '/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf'
# Coastlines: the repo's land110m.json (one folder up from this script).
land = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'land110m.json')))

def polys(gj):
    out = []
    def add(g):
        if g['type'] == 'Polygon': out.append(g['coordinates'])
        elif g['type'] == 'MultiPolygon': out.extend(g['coordinates'])
    for f in gj.get('features', []): add(f['geometry'])
    return out
LAND = polys(land)

def ortho(lat, lon, lat0, lon0):
    p, l, p0, l0 = map(math.radians, (lat, lon, lat0, lon0))
    cosc = math.sin(p0)*math.sin(p) + math.cos(p0)*math.cos(p)*math.cos(l-l0)
    x = math.cos(p)*math.sin(l-l0)
    y = math.cos(p0)*math.sin(p) - math.sin(p0)*math.cos(p)*math.cos(l-l0)
    return x, y, cosc

def lerp(a, b, t): return tuple(int(a[i]+(b[i]-a[i])*t) for i in range(len(a)))

def render(with_text):
    S = SS
    img = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    # rounded-square background, vertical gradient
    bg = Image.new('RGBA', (S, S))
    bd = ImageDraw.Draw(bg)
    for y in range(S):
        bd.line([(0, y), (S, y)], fill=lerp((14, 36, 84, 255), (4, 10, 30, 255), y/S))
    mask = Image.new('L', (S, S), 0)
    ImageDraw.Draw(mask).rounded_rectangle([8, 8, S-8, S-8], radius=190, fill=255)
    img.paste(bg, (0, 0), mask)
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([8, 8, S-8, S-8], radius=190, outline=(60, 110, 200, 255), width=10)

    cx, cy = S/2, (S*0.43 if with_text else S/2)
    R = S*(0.33 if with_text else 0.39)

    # ionosphere glow ring
    glow = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    gd = ImageDraw.Draw(glow)
    for k, a in ((1.20, 40), (1.15, 70), (1.10, 110)):
        r = R*k
        gd.ellipse([cx-r, cy-r, cx+r, cy+r], outline=(90, 170, 255, a), width=int(S*0.018))
    glow = glow.filter(ImageFilter.GaussianBlur(S*0.012))
    img.alpha_composite(glow)

    # globe body with radial shading
    globe = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    gd = ImageDraw.Draw(globe)
    steps = 120
    for i in range(steps):
        t = i/steps; r = R*(1-t)
        ox, oy = cx - R*0.28*t, cy - R*0.30*t
        gd.ellipse([ox-r, oy-r, ox+r, oy+r], fill=lerp((10, 34, 88, 255), (46, 110, 200, 255), t**1.4))
    gmask = Image.new('L', (S, S), 0)
    ImageDraw.Draw(gmask).ellipse([cx-R, cy-R, cx+R, cy+R], fill=255)

    # land (orthographic, centred over North America / Atlantic)
    lat0, lon0 = 32, -70
    ld = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    ldd = ImageDraw.Draw(ld)
    for poly in LAND:
        for ring in poly[:1]:
            pts = []; vis = False
            for lon, lat in ring:
                x, y, c = ortho(lat, lon, lat0, lon0)
                if c < 0:  # clamp hidden points to the limb
                    n = math.hypot(x, y) or 1; x, y = x/n, y/n
                else: vis = True
                pts.append((cx + R*x, cy - R*y))
            if vis and len(pts) > 2:
                ldd.polygon(pts, fill=(92, 156, 235, 235), outline=(150, 200, 255, 255))
    globe.alpha_composite(ld)

    # graticule
    gr = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    grd = ImageDraw.Draw(gr)
    w = max(2, int(S*0.004))
    for lat in range(-60, 61, 30):
        pts = []
        for lon in range(-180, 181, 3):
            x, y, c = ortho(lat, lon, lat0, lon0)
            if c > 0: pts.append((cx+R*x, cy-R*y))
            elif len(pts) > 1: grd.line(pts, fill=(170, 210, 255, 70), width=w); pts = []
        if len(pts) > 1: grd.line(pts, fill=(170, 210, 255, 70), width=w)
    for lon in range(-180, 180, 30):
        pts = []
        for lat in range(-90, 91, 3):
            x, y, c = ortho(lat, lon, lat0, lon0)
            if c > 0: pts.append((cx+R*x, cy-R*y))
            elif len(pts) > 1: grd.line(pts, fill=(170, 210, 255, 70), width=w); pts = []
        if len(pts) > 1: grd.line(pts, fill=(170, 210, 255, 70), width=w)
    globe.alpha_composite(gr)

    # limb shadow / rim light
    rim = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    ImageDraw.Draw(rim).ellipse([cx-R, cy-R, cx+R, cy+R], outline=(190, 225, 255, 200), width=int(S*0.008))
    globe.alpha_composite(rim)
    clipped = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    clipped.paste(globe, (0, 0), gmask)
    img.alpha_composite(clipped)
    img.alpha_composite(rim)

    # radio signal hopping from the station (Michigan) over the Atlantic
    sig = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    sd = ImageDraw.Draw(sig)
    def P(lat, lon, h=0.0):
        x, y, c = ortho(lat, lon, lat0, lon0); return (cx+R*(1+h)*x, cy-R*(1+h)*y)
    stations = [(42.5, -82.9), (50.5, -55.0), (53.5, -25.0), (51.5, 0.0)]
    path = []
    for (a1, o1), (a2, o2) in zip(stations[:-1], stations[1:]):
        for i in range(41):
            t = i/40; h = 0.16*math.sin(math.pi*t)
            path.append(P(a1+(a2-a1)*t, o1+(o2-o1)*t, h))
    for wdt, col in ((int(S*0.034), (80, 170, 255, 90)), (int(S*0.016), (200, 235, 255, 255))):
        sd.line(path, fill=col, width=wdt, joint='curve')
    sig = sig.filter(ImageFilter.GaussianBlur(S*0.002))
    img.alpha_composite(sig)
    d = ImageDraw.Draw(img)
    x0, y0 = P(*stations[0])
    r = S*0.022; d.ellipse([x0-r, y0-r, x0+r, y0+r], fill=(255, 255, 255, 255), outline=(60, 140, 255, 255), width=int(S*0.006))
    for a, o in stations[1:]:
        x, y = P(a, o); r = S*0.013; d.ellipse([x-r, y-r, x+r, y+r], fill=(200, 235, 255, 255))

    if with_text:
        # banner with call sign
        by0, by1 = S*0.745, S*0.905
        ban = Image.new('RGBA', (S, S), (0, 0, 0, 0))
        bdd = ImageDraw.Draw(ban)
        bdd.rounded_rectangle([S*0.08, by0, S*0.92, by1], radius=S*0.05, fill=(6, 18, 52, 235), outline=(90, 160, 255, 255), width=int(S*0.008))
        img.alpha_composite(ban)
        d = ImageDraw.Draw(img)
        size = int(S*0.155)
        font = ImageFont.truetype(FONT, size)
        txt = 'AD8MP'
        while d.textlength(txt, font=font) > S*0.78:
            size -= 4; font = ImageFont.truetype(FONT, size)
        tw = d.textlength(txt, font=font)
        bbox = d.textbbox((0, 0), txt, font=font)
        th = bbox[3]-bbox[1]
        tx, ty = (S-tw)/2, (by0+by1)/2 - th/2 - bbox[1]
        sh = Image.new('RGBA', (S, S), (0, 0, 0, 0))
        ImageDraw.Draw(sh).text((tx, ty+S*0.006), txt, font=font, fill=(0, 0, 0, 200))
        img.alpha_composite(sh.filter(ImageFilter.GaussianBlur(S*0.006)))
        d.text((tx, ty), txt, font=font, fill=(235, 244, 255, 255))
    return img

big = render(True)
small = render(False)
big.save('HFProp-icon-1024.png')
big.resize((256, 256), Image.LANCZOS).save('HFProp-icon-256.png')
sizes = [256, 128, 64, 48, 32, 24, 16]
frames = [(big if s >= 48 else small).resize((s, s), Image.LANCZOS) for s in sizes]
frames[0].save('HFProp.ico', format='ICO', sizes=[(s, s) for s in sizes], append_images=frames[1:])
# preview sheet
sheet = Image.new('RGBA', (1024+40+256+40+128+40+64, 1064), (235, 238, 245, 255))
sheet.alpha_composite(big, (20, 20))
x = 1064
for s in (256, 48, 32, 16):
    f = (big if s >= 48 else small).resize((s, s), Image.LANCZOS)
    sheet.alpha_composite(f, (x, 20)); x += s + 30
sheet.save('preview.png')
print('ok')
