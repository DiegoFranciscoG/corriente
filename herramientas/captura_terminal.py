"""Convierte la salida de un comando en una captura PNG de terminal.

Uso: comando | python3 herramientas/captura_terminal.py "titulo" salida.png
"""
import sys
from PIL import Image, ImageDraw, ImageFont

FUENTE = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"


def main():
    titulo, destino = sys.argv[1], sys.argv[2]
    lineas = [f"$ {titulo}"] + sys.stdin.read().rstrip("\n").split("\n")
    fuente = ImageFont.truetype(FUENTE, 15)
    alto_linea = 21
    ancho = max(int(fuente.getlength(l)) for l in lineas) + 48
    alto = alto_linea * len(lineas) + 70
    img = Image.new("RGB", (max(ancho, 700), alto), "#0f1b2d")
    d = ImageDraw.Draw(img)
    d.rectangle([0, 0, img.width, 34], fill="#1c2b44")
    for i, color in enumerate(["#ff5f57", "#febc2e", "#28c840"]):
        d.ellipse([16 + i * 22, 11, 28 + i * 22, 23], fill=color)
    y = 48
    for i, l in enumerate(lineas):
        color = "#9fe0b4" if i == 0 else ("#f2c66d" if '"confianza"' in l or '"horario"' in l else "#dbe4f0")
        d.text((24, y), l, font=fuente, fill=color)
        y += alto_linea
    img.save(destino)


if __name__ == "__main__":
    main()
