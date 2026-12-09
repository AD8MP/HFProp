#!/usr/bin/env python3
"""Build web/mapdata.json for the "Aim at" Map picker.

Sources (all public domain):
  - Natural Earth 1:50m admin-0 countries      ne_50m_admin_0_countries.geojson
  - Natural Earth 1:50m admin-1 (Canada only)  ne_50m_admin_1_states_provinces.geojson
  - us-atlas 3 (US Census) states + counties   counties-10m.json (TopoJSON)

Usage:
  python3 tools/build_mapdata.py COUNTRIES.geojson ADMIN1.geojson COUNTIES-10m.json web/mapdata.json

Output format (compact): every layer is a list of features
  {"n": name, "x": label lon, "y": label lat, "r": label rank (countries), "p": [ring, ...]}
where each ring is a flat list of integers [lon0, lat0, dlon1, dlat1, ...]
(first point absolute, then deltas) in units of 1/Q degree, Q given per layer.
"""
import json
import sys


def rings_of(geom):
    if geom is None:
        return []
    t = geom["type"]
    if t == "Polygon":
        return list(geom["coordinates"])
    if t == "MultiPolygon":
        return [r for poly in geom["coordinates"] for r in poly]
    if t == "GeometryCollection":
        return [r for g in geom["geometries"] for r in rings_of(g)]
    return []


def encode(ring, q):
    out, prev, first = [], None, None
    for lon, lat in ring:
        p = (round(lon * q), round(lat * q))
        if p == prev:
            continue
        if prev is None:
            out += [p[0], p[1]]
        else:
            out += [p[0] - prev[0], p[1] - prev[1]]
        prev = p
    return out if len(out) >= 6 else None


def ring_area(r):
    a = 0.0
    for i in range(len(r) - 1):
        a += r[i][0] * r[i + 1][1] - r[i + 1][0] * r[i][1]
    return a / 2


def centroid(r):
    a, cx, cy = 0.0, 0.0, 0.0
    for i in range(len(r) - 1):
        f = r[i][0] * r[i + 1][1] - r[i + 1][0] * r[i][1]
        a += f
        cx += (r[i][0] + r[i + 1][0]) * f
        cy += (r[i][1] + r[i + 1][1]) * f
    if abs(a) < 1e-12:
        xs = [p[0] for p in r]
        ys = [p[1] for p in r]
        return (min(xs) + max(xs)) / 2, (min(ys) + max(ys)) / 2
    return cx / (3 * a), cy / (3 * a)


def label_point(rings):
    big = max(rings, key=lambda r: abs(ring_area(r)))
    return centroid(big)


def feature(name, rings, q, lx=None, ly=None, rank=None):
    enc = [e for e in (encode(r, q) for r in rings) if e]
    if not enc:
        return None
    if lx is None:
        lx, ly = label_point(rings)
    f = {"n": name, "x": round(lx, 3), "y": round(ly, 3), "p": enc}
    if rank is not None:
        f["r"] = rank
    return f


def topo_decode(t):
    tf = t.get("transform")
    arcs = []
    for a in t["arcs"]:
        x = y = 0
        pts = []
        for p in a:
            if tf:
                x += p[0]
                y += p[1]
                pts.append((x * tf["scale"][0] + tf["translate"][0], y * tf["scale"][1] + tf["translate"][1]))
            else:
                pts.append((p[0], p[1]))
        arcs.append(pts)

    def arc(i):
        return arcs[i] if i >= 0 else arcs[~i][::-1]

    def ring(ids):
        pts = []
        for i in ids:
            a = arc(i)
            pts += a[1:] if pts else a
        return pts

    def geom_rings(g):
        if g["type"] == "Polygon":
            return [ring(r) for r in g["arcs"]]
        if g["type"] == "MultiPolygon":
            return [ring(r) for p in g["arcs"] for r in p]
        return []

    return geom_rings


def main(countries_fn, admin1_fn, counties_fn, out_fn):
    out = {"q": {"countries": 100, "provinces": 100, "states": 1000, "counties": 1000}}

    cj = json.load(open(countries_fn, encoding="utf-8"))
    out["countries"] = []
    for f in cj["features"]:
        p = f["properties"]
        ft = feature(p.get("NAME") or p.get("ADMIN"), rings_of(f["geometry"]), 100,
                     p.get("LABEL_X"), p.get("LABEL_Y"), p.get("LABELRANK", 5))
        if ft:
            out["countries"].append(ft)

    aj = json.load(open(admin1_fn, encoding="utf-8"))
    out["provinces"] = []
    for f in aj["features"]:
        p = f["properties"]
        if p.get("adm0_a3") != "CAN":
            continue
        ft = feature(p["name"], rings_of(f["geometry"]), 100, p.get("longitude"), p.get("latitude"))
        if ft:
            out["provinces"].append(ft)

    tj = json.load(open(counties_fn, encoding="utf-8"))
    dec = topo_decode(tj)
    states = {}
    out["states"] = []
    for g in tj["objects"]["states"]["geometries"]:
        states[g["id"]] = g["properties"]["name"]
        ft = feature(g["properties"]["name"], dec(g), 1000)
        if ft:
            out["states"].append(ft)
    out["counties"] = []
    for g in tj["objects"]["counties"]["geometries"]:
        ft = feature(g["properties"]["name"], dec(g), 1000)
        if ft:
            ft["s"] = states.get(g["id"][:2], "")
            out["counties"].append(ft)

    with open(out_fn, "w", encoding="utf-8") as fh:
        json.dump(out, fh, ensure_ascii=False, separators=(",", ":"))


if __name__ == "__main__":
    if len(sys.argv) != 5:
        sys.exit(__doc__)
    main(*sys.argv[1:])
