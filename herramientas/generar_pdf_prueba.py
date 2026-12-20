"""Genera PDF de prueba con la plantilla de mantenimientos del MAE.

Las filas copian el texto publicado para el sábado 17 de octubre de 2026
(EEQ y Centrosur). Sirven como casos de prueba hasta guardar los PDF
originales; no son documentos oficiales.

Uso: python3 herramientas/generar_pdf_prueba.py recolector/testdata
"""
import sys
from pathlib import Path

from reportlab.lib import colors
from reportlab.lib.pagesizes import landscape, A4
from reportlab.lib.styles import getSampleStyleSheet
from reportlab.platypus import Paragraph, SimpleDocTemplate, Spacer, Table, TableStyle

ENCABEZADO = ["ZONA DE MANTENIMIENTO", "SECTORES", "TIPO DE TRABAJO", "HORARIO"]

DOCUMENTOS = {
    "mae-eeq-2026-10-17": {
        "titulo": "SÁBADO 17 DE OCTUBRE DE 2026",
        "bloques": [
            ("PICHINCHA", [
                ("SANGOLQUÍ", "VÍA AMAGUAÑA, SAN JUAN, SAN LUIS", "MANTENIMIENTO PERIÓDICO", "03:00 a 06:00"),
                ("TUMBACO", "TUMBACO, EL CHICHE - AV. OSWALDO GUAYASAMÍN", "MANTENIMIENTO EMERGENTE", "03:00 a 06:00"),
            ]),
        ],
    },
    "mae-centrosur-2026-10-17": {
        "titulo": "SÁBADO 17 DE OCTUBRE DE 2026",
        "bloques": [
            ("MORONA SANTIAGO", [
                ("SUCÚA Y LOGROÑO",
                 "La Delicia, Nuevo Triunfo, Plan Grande, Ayancas, Río Blanco, Santa Marianita, Sucúa, Huambi, Logroño, Shimpis",
                 "MANTENIMIENTO DE ESTRUCTURAS DE SOPORTE", "03:00 a 06:00"),
                ("SUCÚA", "SEIPA / EL TESORO", "RECALIBRACIÓN DE REDES", "05:00 a 06:00"),
                ("LOGROÑO", "Yukuteis, Seipa, Cayamas, Logroño",
                 "CAMBIO DE SECCIONADORES Y PARARRAYOS", "03:00 a 06:00"),
            ]),
        ],
    },
}


def construir(nombre, datos, destino):
    estilos = getSampleStyleSheet()
    celda = estilos["BodyText"]
    doc = SimpleDocTemplate(str(destino / f"{nombre}.pdf"), pagesize=landscape(A4),
                            title="Mantenimientos programados (prueba)", author="corriente")
    historia = [Paragraph(datos["titulo"], estilos["Title"]), Spacer(1, 12)]
    filas = [ENCABEZADO]
    estilo = [
        ("GRID", (0, 0), (-1, -1), 0.5, colors.grey),
        ("BACKGROUND", (0, 0), (-1, 0), colors.HexColor("#1f3b70")),
        ("TEXTCOLOR", (0, 0), (-1, 0), colors.white),
        ("VALIGN", (0, 0), (-1, -1), "MIDDLE"),
    ]
    for provincia, registros in datos["bloques"]:
        estilo.append(("SPAN", (0, len(filas)), (-1, len(filas))))
        estilo.append(("BACKGROUND", (0, len(filas)), (-1, len(filas)), colors.HexColor("#e8eef9")))
        filas.append([provincia, "", "", ""])
        for zona, sect, tipo, hora in registros:
            filas.append([Paragraph(zona, celda), Paragraph(sect, celda), Paragraph(tipo, celda), hora])
    tabla = Table(filas, colWidths=[150, 330, 190, 100], repeatRows=1)
    tabla.setStyle(TableStyle(estilo))
    historia.append(tabla)
    doc.build(historia)


def main():
    destino = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    destino.mkdir(parents=True, exist_ok=True)
    for nombre, datos in DOCUMENTOS.items():
        construir(nombre, datos, destino)


if __name__ == "__main__":
    main()
