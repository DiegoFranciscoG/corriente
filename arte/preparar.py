"""Pasa los dibujos a WebP y saca el ícono, la portada para compartir y las medidas.

Uso:  python arte/preparar.py carpeta-de-edificio.py
"""
import pathlib
import shutil
import sys

from PIL import Image

RAIZ = pathlib.Path(__file__).resolve().parent.parent / "web"
origen = pathlib.Path(sys.argv[1])
fotos = {n: Image.open(origen / f"{n}.png").convert("RGBA") for n in ("prendida", "cortada")}
ancho = fotos["prendida"].width
for nombre, foto in fotos.items():
    for w in (ancho, 1200):
        f = foto if w == ancho else foto.resize((w, round(foto.height * w / ancho)), Image.LANCZOS)
        f.save(RAIZ / "public" / f"{nombre}-{w}.webp", quality=80, method=6, alpha_quality=90)

(RAIZ / "src" / "arte").mkdir(exist_ok=True)
shutil.copyfile(origen / "ventanas.json", RAIZ / "src" / "arte" / "ventanas.json")


def cielo(w, h):
    tira = Image.new("RGB", (1, h))
    alto, bajo = (20, 36, 60), (201, 138, 120)
    for y in range(h):
        t = max(0, (y / h - .35) / .65) ** 1.5
        tira.putpixel((0, y), tuple(round(a + (b - a) * t) for a, b in zip(alto, bajo)))
    return tira.resize((w, h)).convert("RGBA")


def escena(horas):
    import json
    m = json.loads((origen / "ventanas.json").read_text())
    base = fotos["prendida"].copy()
    W, H = base.size
    for v in m["ventanas"]:
        if v["hora"] in horas:
            mx = (m["modulo"][0] - m["ventana"][0]) / 2
            mz = (m["modulo"][1] - m["ventana"][1]) / 2
            caja = tuple(round(x) for x in ((v["x"] - mx) / 100 * W, (v["y"] - mz) / 100 * H,
                                            (v["x"] - mx + m["modulo"][0]) / 100 * W, (v["y"] - mz + m["modulo"][1]) / 100 * H))
            base.paste(fotos["cortada"].crop(caja), caja)
    return base, m


# Ícono: dos ventanas, una prendida y la de al lado sin luz.
base, m = escena({19})
W, H = base.size
v = next(x for x in m["ventanas"] if x["hora"] == 18)
lado = round(m["modulo"][0] / 100 * W * 2)
x0 = round((v["x"] - (m["modulo"][0] - m["ventana"][0]) / 2) / 100 * W)
y0 = round((v["y"] + m["ventana"][1] / 2) / 100 * H - lado / 2)
icono = cielo(lado, lado)
icono.alpha_composite(base.crop((x0, y0, x0 + lado, y0 + lado)))
for n in (192, 512):
    icono.convert("RGB").resize((n, n), Image.LANCZOS).save(RAIZ / "public" / f"icono-{n}.png", optimize=True)

# Imagen que sale al compartir el enlace.
w, h = 1200, 630
f = base.resize((w, round(H * w / W)), Image.LANCZOS)
p = cielo(w, h)
p.alpha_composite(f, (0, h - f.height)) if f.height <= h else p.alpha_composite(f.crop((0, f.height - h, w, f.height)))
p.convert("RGB").save(RAIZ / "public" / "portada.jpg", quality=84, optimize=True)
print({x.name: x.stat().st_size // 1024 for x in (RAIZ / "public").iterdir() if x.is_file()})
