"""Arma datos/territorio a partir de dos fuentes abiertas ya descargadas.

- Códigos y nombres: Clasificador Geográfico Estadístico 2026 del INEC, tomado de
  los archivos *.data.js del paquete npm ecuador-utils 2.0.0 (MIT).
- Límites de cantones: github.com/pabl-o-ce/Ecuador-geoJSON (MIT), simplificados
  antes con mapshaper para que los vecinos sigan compartiendo borde.

Uso: python3 herramientas/preparar_territorio.py CARPETA_GEO CANTONES_SIMPLES.geojson
"""

import csv
import difflib
import json
import re
import sys
import unicodedata
from pathlib import Path

SALIDA = Path(__file__).resolve().parent.parent / "datos" / "territorio"

# Nombres que la capa escribe distinto al INEC.
ALIAS = {
    "crnel. marcelino mariduena": "coronel marcelino mariduena",
    "gnral. antonio elizalde": "general antonio elizalde",
    "alfredo baquerizo moreno": "alfredo baquerizo moreno (jujan)",
    "empalme": "el empalme",
    "orellana": "francisco de orellana",
}

# La capa es anterior a 2013, cuando La Concordia pasó a Santo Domingo.
CAMBIOS = {("Esmeraldas", "LA CONCORDIA"): "2302"}


def normalizar(texto: str) -> str:
    sin_tildes = unicodedata.normalize("NFD", texto.replace("Ð", "Ñ").replace("ð", "ñ"))
    limpio = "".join(c for c in sin_tildes if unicodedata.category(c) != "Mn").lower()
    limpio = re.sub(r"\s+", " ", limpio).strip()
    return ALIAS.get(limpio, limpio)


def leer_pares(ruta: Path) -> list[tuple[str, str]]:
    pares = re.findall(r'\["(\d+)",\s*("(?:[^"\\]|\\.)*")', ruta.read_text(encoding="utf-8"))
    return [(codigo, json.loads(nombre)) for codigo, nombre in pares]


def redondear(coords):
    if isinstance(coords[0], (int, float)):
        return [round(coords[0], 4), round(coords[1], 4)]
    return [redondear(c) for c in coords]


def main() -> None:
    carpeta, capa = Path(sys.argv[1]), Path(sys.argv[2])
    provincias = leer_pares(carpeta / "provinces.data.js")
    cantones = leer_pares(carpeta / "cantons.data.js")
    parroquias = leer_pares(carpeta / "parishes.data.js")
    SALIDA.mkdir(parents=True, exist_ok=True)

    with (SALIDA / "divisiones.csv").open("w", newline="", encoding="utf-8") as f:
        w = csv.writer(f, lineterminator="\n")
        w.writerow(["dpa", "nivel", "nombre"])
        for nivel, filas in (("provincia", provincias), ("canton", cantones), ("parroquia", parroquias)):
            w.writerows([codigo, nivel, nombre] for codigo, nombre in sorted(filas))

    por_provincia = {normalizar(n): c for c, n in provincias}
    nombres = {c: normalizar(n) for c, n in cantones}
    usados, salida, sueltos = set(), [], []
    for f in json.loads(capa.read_text(encoding="utf-8"))["features"]:
        p = f["properties"]
        fijo = CAMBIOS.get((p["province"], p["canton"]))
        prov = fijo[:2] if fijo else por_provincia.get(normalizar(p["province"]))
        if prov is None:
            sueltos.append(f'{p["canton"]} ({p["province"]})')
            continue
        opciones = {n: c for c, n in nombres.items() if c.startswith(prov) and c not in usados}
        nombre = normalizar(p["canton"])
        codigo = fijo or opciones.get(nombre)
        if codigo is None:
            parecidos = difflib.get_close_matches(nombre, opciones, n=1, cutoff=0.45)
            contenidos = [n for n in opciones if n in nombre or nombre in n]
            elegido = (contenidos or parecidos or [None])[0]
            print(f"  {p['canton']} ({p['province']}) -> {elegido}")
            codigo = opciones.get(elegido)
        if codigo is None:
            sueltos.append(f'{p["canton"]} ({p["province"]})')
            continue
        usados.add(codigo)
        geometria = {"type": f["geometry"]["type"], "coordinates": redondear(f["geometry"]["coordinates"])}
        salida.append({"type": "Feature", "properties": {"dpa": codigo}, "geometry": geometria})

    salida.sort(key=lambda f: f["properties"]["dpa"])
    with (SALIDA / "cantones.geojson").open("w", encoding="utf-8") as f:
        f.write('{"type":"FeatureCollection","features":[\n')
        f.write(",\n".join(json.dumps(x, separators=(",", ":")) for x in salida))
        f.write("\n]}\n")
    print("con límite:", len(salida), "de", len(cantones))
    print("sin límite:", [n for c, n in cantones if c not in usados])
    print("sin código:", sueltos)


if __name__ == "__main__":
    main()
