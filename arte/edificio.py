"""Dibuja el edificio de la portada: 24 ventanas, una por cada hora del día.

Cuatro pisos de seis ventanas: madrugada, mañana, tarde y noche. Se saca dos veces
desde el mismo sitio, con la luz prendida y con la luz cortada; la web muestra el
pedazo de la segunda imagen que corresponde a las horas del corte.

Uso:  python arte/edificio.py --salida carpeta [--ancho 2400] [--muestras 64]
Necesita: pip install bpy pillow
"""
import argparse
import json
import math
import pathlib
import random

import bpy

COLUMNAS, PISOS = 6, 4
MODULO_X, MODULO_Z = 2.5, 2.75
COLUMNA, VIGA = 0.30, 0.34
VENTANA_X, VENTANA_Z = 1.50, 1.45
ZOCALO, TECHO = 1.0, 0.25
FONDO = 2.2  # profundidad de cada cuarto

azar = random.Random(7)


def material(nombre, color, rugosidad=0.85, metal=0.0):
    m = bpy.data.materials.new(nombre)
    m.use_nodes = True
    b = m.node_tree.nodes["Principled BSDF"]
    b.inputs["Base Color"].default_value = (*color, 1)
    b.inputs["Roughness"].default_value = rugosidad
    b.inputs["Metallic"].default_value = metal
    return m


def con_manchas(m, claro, oscuro, escala=1.6, relieve=0.25):
    """Concreto real: manchas de humedad, poros y chorreados."""
    nt = m.node_tree
    n, l = nt.nodes, nt.links
    b = n["Principled BSDF"]
    coord = n.new("ShaderNodeTexCoord")
    mapa = n.new("ShaderNodeMapping")
    mapa.inputs["Scale"].default_value = (1, 1, 0.35)  # las manchas bajan con el agua
    grande = n.new("ShaderNodeTexNoise")
    grande.inputs["Scale"].default_value = escala
    grande.inputs["Detail"].default_value = 9
    grande.inputs["Roughness"].default_value = 0.65
    fino = n.new("ShaderNodeTexNoise")
    fino.inputs["Scale"].default_value = 55
    fino.inputs["Detail"].default_value = 4
    rampa = n.new("ShaderNodeValToRGB")
    rampa.color_ramp.elements[0].position, rampa.color_ramp.elements[1].position = 0.34, 0.68
    rampa.color_ramp.elements[0].color = (*oscuro, 1)
    rampa.color_ramp.elements[1].color = (*claro, 1)
    golpe = n.new("ShaderNodeBump")
    golpe.inputs["Strength"].default_value = relieve
    golpe.inputs["Distance"].default_value = 0.02
    l.new(coord.outputs["Object"], mapa.inputs["Vector"])
    l.new(mapa.outputs["Vector"], grande.inputs["Vector"])
    l.new(coord.outputs["Object"], fino.inputs["Vector"])
    l.new(grande.outputs["Fac"], rampa.inputs["Fac"])
    l.new(rampa.outputs["Color"], b.inputs["Base Color"])
    l.new(fino.outputs["Fac"], golpe.inputs["Height"])
    l.new(golpe.outputs["Normal"], b.inputs["Normal"])
    return rampa


def bloque_visto():
    """Bloque de concreto sin enlucir, con la mezcla que se desborda en las juntas."""
    m = material("bloque", (0.4, 0.4, 0.38))
    nt = m.node_tree
    n, l = nt.nodes, nt.links
    b = n["Principled BSDF"]
    coord = n.new("ShaderNodeTexCoord")
    giro = n.new("ShaderNodeMapping")
    giro.inputs["Rotation"].default_value = (math.radians(90), 0, 0)
    ladrillo = n.new("ShaderNodeTexBrick")
    ladrillo.offset = 0.5
    ladrillo.inputs["Scale"].default_value = 1
    ladrillo.inputs["Brick Width"].default_value = 0.40
    ladrillo.inputs["Row Height"].default_value = 0.20
    ladrillo.inputs["Mortar Size"].default_value = 0.012
    ladrillo.inputs["Mortar Smooth"].default_value = 0.4
    ladrillo.inputs["Color1"].default_value = (0.33, 0.33, 0.32, 1)
    ladrillo.inputs["Color2"].default_value = (0.47, 0.46, 0.43, 1)
    ladrillo.inputs["Mortar"].default_value = (0.58, 0.57, 0.54, 1)
    ruido = n.new("ShaderNodeTexNoise")
    ruido.inputs["Scale"].default_value = 38
    ruido.inputs["Detail"].default_value = 6
    mancha = n.new("ShaderNodeTexNoise")
    mancha.inputs["Scale"].default_value = 0.9
    mancha.inputs["Detail"].default_value = 8
    mezcla = n.new("ShaderNodeMix")
    mezcla.data_type, mezcla.blend_type = "RGBA", "MULTIPLY"
    mezcla.inputs["Factor"].default_value = 0.55
    suma = n.new("ShaderNodeMath")
    suma.operation = "MULTIPLY_ADD"
    suma.inputs[1].default_value = 0.35
    golpe = n.new("ShaderNodeBump")
    golpe.inputs["Strength"].default_value = 0.8
    golpe.inputs["Distance"].default_value = 0.02
    l.new(coord.outputs["Object"], giro.inputs["Vector"])
    l.new(giro.outputs["Vector"], ladrillo.inputs["Vector"])
    l.new(coord.outputs["Object"], ruido.inputs["Vector"])
    l.new(coord.outputs["Object"], mancha.inputs["Vector"])
    l.new(ladrillo.outputs["Color"], mezcla.inputs["A"])
    l.new(mancha.outputs["Color"], mezcla.inputs["B"])
    l.new(mezcla.outputs["Result"], b.inputs["Base Color"])
    l.new(ruido.outputs["Fac"], suma.inputs[0])
    l.new(ladrillo.outputs["Fac"], suma.inputs[2])
    l.new(suma.outputs["Value"], golpe.inputs["Height"])
    l.new(golpe.outputs["Normal"], b.inputs["Normal"])
    return m


def caja(nombre, centro, tamano, mat, bisel=0.0):
    bpy.ops.mesh.primitive_cube_add(size=1, location=centro)
    o = bpy.context.object
    o.name, o.scale = nombre, tamano
    bpy.ops.object.transform_apply(scale=True)
    o.data.materials.append(mat)
    if bisel:
        mod = o.modifiers.new("bisel", "BEVEL")
        mod.width, mod.segments = bisel, 2
    return o


def tubo(puntos, radio, mat, nombre="tubo"):
    c = bpy.data.curves.new(nombre, "CURVE")
    c.dimensions, c.bevel_depth, c.bevel_resolution = "3D", radio, 3
    s = c.splines.new("POLY")
    s.points.add(len(puntos) - 1)
    for p, q in zip(s.points, puntos):
        p.co = (*q, 1)
    o = bpy.data.objects.new(nombre, c)
    o.data.materials.append(mat)
    bpy.context.collection.objects.link(o)
    return o


def cable(a, b, caida, radio, mat):
    n = 28
    pts = []
    for i in range(n + 1):
        t = i / n
        pts.append(tuple(a[k] + (b[k] - a[k]) * t - (caida * 4 * t * (1 - t) if k == 2 else 0) for k in range(3)))
    return tubo(pts, radio, mat, "cable")


def cortina(x0, x1, z0, z1, y, mat, ondas):
    """Tela con pliegues."""
    pasos = 60
    verts, caras = [], []
    fase = azar.random() * 6
    for i in range(pasos + 1):
        t = i / pasos
        x = x0 + (x1 - x0) * t
        d = 0.035 * math.sin(t * ondas * math.tau + fase) + 0.012 * math.sin(t * ondas * 2.7 * math.tau)
        verts += [(x, y + d, z0 + 0.02 * math.sin(t * 9)), (x, y + d * 0.6, z1)]
    for i in range(pasos):
        caras.append((2 * i, 2 * i + 2, 2 * i + 3, 2 * i + 1))
    malla = bpy.data.meshes.new("cortina")
    malla.from_pydata(verts, [], caras)
    o = bpy.data.objects.new("cortina", malla)
    for p in malla.polygons:
        p.use_smooth = True
    malla.materials.append(mat)
    bpy.context.collection.objects.link(o)


def tela(nombre, color):
    m = material(nombre, color, 0.95)
    nt = m.node_tree
    b = nt.nodes["Principled BSDF"]
    luz = nt.nodes.new("ShaderNodeBsdfTranslucent")
    luz.inputs["Color"].default_value = (*color, 1)
    mezcla = nt.nodes.new("ShaderNodeMixShader")
    mezcla.inputs["Fac"].default_value = 0.55  # la tela deja pasar la luz del foco
    nt.links.new(b.outputs["BSDF"], mezcla.inputs[1])
    nt.links.new(luz.outputs["BSDF"], mezcla.inputs[2])
    nt.links.new(mezcla.outputs["Shader"], nt.nodes["Material Output"].inputs["Surface"])
    return m


def armar():
    bpy.ops.wm.read_factory_settings(use_empty=True)
    ancho = COLUMNAS * MODULO_X
    alto = ZOCALO + PISOS * MODULO_Z + TECHO
    bloque = bloque_visto()
    concreto = material("concreto", (0.5, 0.49, 0.46))
    con_manchas(concreto, (0.56, 0.55, 0.51), (0.27, 0.27, 0.26))
    zocalo = material("zocalo", (0.2, 0.06, 0.04))
    con_manchas(zocalo, (0.27, 0.075, 0.055), (0.15, 0.045, 0.035), 2.2)
    aluminio = material("aluminio", (0.55, 0.56, 0.57), 0.35, 1.0)
    hierro = material("hierro", (0.16, 0.07, 0.035), 0.9)
    negro = material("cable", (0.012, 0.012, 0.014), 0.6)
    poste = material("poste", (0.45, 0.44, 0.41))
    con_manchas(poste, (0.5, 0.49, 0.46), (0.3, 0.3, 0.28), 3)
    vidrio = material("vidrio", (0.8, 0.88, 0.9), 0.03)
    vidrio.node_tree.nodes["Principled BSDF"].inputs["Transmission Weight"].default_value = 1
    vidrio.node_tree.nodes["Principled BSDF"].inputs["IOR"].default_value = 1.12
    foco = material("foco", (1, 0.8, 0.5))
    foco.node_tree.nodes["Principled BSDF"].inputs["Emission Color"].default_value = (1, 0.72, 0.4, 1)
    foco.node_tree.nodes["Principled BSDF"].inputs["Emission Strength"].default_value = 40
    pinturas = [material(f"pared{i}", c) for i, c in enumerate([
        (0.42, 0.66, 0.60), (0.78, 0.45, 0.40), (0.80, 0.68, 0.36), (0.38, 0.55, 0.72), (0.74, 0.70, 0.62), (0.66, 0.50, 0.66)])]
    telas = [tela(f"tela{i}", c) for i, c in enumerate([
        (0.75, 0.22, 0.18), (0.82, 0.78, 0.68), (0.22, 0.42, 0.38), (0.80, 0.52, 0.20), (0.35, 0.35, 0.58), (0.86, 0.62, 0.60)])]
    planta = material("planta", (0.05, 0.16, 0.05), 0.6)
    maceta = material("maceta", (0.42, 0.14, 0.07), 0.9)
    madera = material("madera", (0.16, 0.08, 0.035), 0.6)

    luces, cuadros = [], []
    for piso in range(PISOS):
        z0 = ZOCALO + (PISOS - 1 - piso) * MODULO_Z  # la madrugada va arriba
        for col in range(COLUMNAS):
            x = (col - (COLUMNAS - 1) / 2) * MODULO_X
            zc = z0 + VIGA / 2 + (MODULO_Z - VIGA) / 2 + 0.05
            mx, mz = VENTANA_X / 2, VENTANA_Z / 2
            izq, der = x - MODULO_X / 2, x + MODULO_X / 2
            aba, arr = z0, z0 + MODULO_Z
            # pared alrededor del hueco
            for (a, b, c, d) in [(izq, x - mx, aba, arr), (x + mx, der, aba, arr), (x - mx, x + mx, aba, zc - mz), (x - mx, x + mx, zc + mz, arr)]:
                caja("muro", ((a + b) / 2, 0.075, (c + d) / 2), (b - a, 0.15, d - c), bloque)
            # antepecho de concreto
            caja("antepecho", (x, -0.03, zc - mz - 0.035), (VENTANA_X + 0.18, 0.26, 0.07), concreto, 0.008)
            caja("dintel", (x, 0.06, zc + mz + 0.07), (VENTANA_X + 0.3, 0.16, 0.14), concreto, 0.008)
            # marco
            for (cx, cz, tx, tz) in [(x, zc + mz - .025, VENTANA_X, .05), (x, zc - mz + .025, VENTANA_X, .05), (x - mx + .025, zc, .05, VENTANA_Z),
                                     (x + mx - .025, zc, .05, VENTANA_Z), (x, zc, .05, VENTANA_Z)]:
                caja("marco", (cx, 0.10, cz), (tx, 0.05, tz), aluminio, 0.006)
            caja("vidrio", (x, 0.11, zc), (VENTANA_X - .06, 0.006, VENTANA_Z - .06), vidrio)
            # cuarto
            pared = azar.choice(pinturas)
            y0, y1 = 0.16, 0.16 + FONDO
            caja("fondo", (x, y1, (aba + arr) / 2), (MODULO_X, 0.05, MODULO_Z), pared)
            for lado in (izq + .02, der - .02):
                caja("lado", (lado, (y0 + y1) / 2, (aba + arr) / 2), (0.04, FONDO, MODULO_Z), pared)
            caja("losa", (x, (y0 + y1) / 2, arr - .05), (MODULO_X, FONDO, 0.1), pinturas[4])
            caja("piso", (x, (y0 + y1) / 2, aba + .05), (MODULO_X, FONDO, 0.1), madera)
            # foco colgado del cable
            fx = x + azar.uniform(-0.45, 0.45)
            fz = arr - azar.uniform(0.55, 0.8)
            fy = 0.9 + azar.random() * 0.4
            tubo([(fx, fy, arr - .1), (fx, fy, fz + .05)], 0.008, negro)
            bpy.ops.mesh.primitive_uv_sphere_add(radius=0.055, location=(fx, fy, fz), segments=24, ring_count=12)
            bola = bpy.context.object
            bola.data.materials.append(foco)
            luz = bpy.data.lights.new("bombillo", "POINT")
            luz.energy = azar.uniform(44, 72)
            luz.color = azar.choice([(1, .60, .26), (1, .66, .33), (1, .55, .22), (1, .74, .46)])
            luz.shadow_soft_size = 0.06
            ol = bpy.data.objects.new("bombillo", luz)
            ol.location = (fx, fy - .02, fz - .09)
            bpy.context.collection.objects.link(ol)
            luces.append((ol, bola))
            # cortinas y cosas: ninguna ventana igual a otra
            tela_ = azar.choice(telas)
            t = azar.random()
            if t < .42:
                w = azar.uniform(.30, .5)
                cortina(x - mx - .03, x - mx + w, zc - mz - .08, zc + mz + .05, .24, tela_, 5)
                cortina(x + mx - w * azar.uniform(.8, 1.2), x + mx + .03, zc - mz - .08, zc + mz + .05, .24, tela_, 5)
            elif t < .66:
                cortina(x - mx - .03, x + mx * azar.uniform(-.1, .35), zc - mz - .08, zc + mz + .05, .24, tela_, 8)
            elif t < .8:
                cortina(x - mx - .03, x + mx + .03, zc - mz * azar.uniform(-.1, .5), zc + mz + .05, .24, tela_, 9)
            if azar.random() < .34:
                px = x + azar.choice([-1, 1]) * azar.uniform(.25, .5)
                bpy.ops.mesh.primitive_cone_add(vertices=20, radius1=.075, radius2=.105, depth=.17, location=(px, -.06, zc - mz + .085))
                bpy.context.object.data.materials.append(maceta)
                for _ in range(26):
                    ang, largo = azar.random() * math.tau, azar.uniform(.12, .34)
                    dx, dy = math.cos(ang) * largo * .7, math.sin(ang) * largo * .35
                    base = (px, -.06, zc - mz + .16)
                    tubo([base, (px + dx * .5, -.06 + dy * .5, base[2] + largo * .75), (px + dx, -.06 + dy, base[2] + largo * azar.uniform(.45, .95))],
                         .011, planta, "hoja")
            if azar.random() < .3:
                caja("cuadro", (x + azar.uniform(-.4, .4), y1 - .05, zc + .1), (.5, .03, .38), azar.choice(telas))
            if azar.random() < .4:
                caja("mueble", (x + azar.uniform(-.5, .5), y1 - .35, aba + .55), (.8, .5, .95), madera, .01)
            cuadros.append({"hora": piso * 6 + col, "x": x, "z": zc, "izq": izq, "der": der, "aba": aba, "arr": arr})
        caja("viga", (0, -0.02, z0 + MODULO_Z), (ancho + COLUMNA, 0.24, VIGA), concreto, 0.012)
    for i in range(COLUMNAS + 1):
        x = (i - COLUMNAS / 2) * MODULO_X
        caja("columna", (x, -0.03, alto / 2), (COLUMNA, 0.26, alto), concreto, 0.012)
        # varillas esperando el siguiente piso
        for dx in (-.09, .09):
            for y in (-.1, .06):
                torcida = azar.uniform(-.06, .06)
                h = azar.uniform(.75, 1.2)
                tubo([(x + dx, y, alto - .1), (x + dx, y, alto + h * .6), (x + dx + torcida, y, alto + h)], .011, hierro, "varilla")
        for z in (alto + .2, alto + .42):
            tubo([(x - .09, -.1, z), (x + .09, -.1, z), (x + .09, .06, z), (x - .09, .06, z), (x - .09, -.1, z)], .006, hierro, "estribo")
    caja("viga", (0, -0.02, ZOCALO), (ancho + COLUMNA, 0.24, VIGA), concreto, 0.012)
    caja("zocalo", (0, 0.05, ZOCALO / 2), (ancho, 0.2, ZOCALO), zocalo)
    caja("losa", (0, 1.2, alto - TECHO / 2), (ancho + .5, 3.0, TECHO), concreto, 0.015)
    # terraza: tanque de agua, tapia y ropa tendida
    tanque = material("tanque", (0.02, 0.10, 0.22), 0.45)
    bpy.ops.mesh.primitive_cylinder_add(vertices=64, radius=.62, depth=1.15, location=(4.6, 1.3, alto + .95))
    t_ = bpy.context.object
    t_.data.materials.append(tanque)
    bpy.ops.object.shade_smooth()
    for z in (alto + .6, alto + .95, alto + 1.3):
        bpy.ops.mesh.primitive_torus_add(major_radius=.62, minor_radius=.022, location=(4.6, 1.3, z), major_segments=64)
        bpy.context.object.data.materials.append(tanque)
    bpy.ops.mesh.primitive_cone_add(vertices=64, radius1=.63, radius2=.2, depth=.2, location=(4.6, 1.3, alto + 1.62))
    bpy.context.object.data.materials.append(tanque)
    caja("base", (4.6, 1.3, alto + .18), (1.5, 1.5, .36), bloque)
    for x in (-5.6, -1.6):
        tubo([(x, .9, alto), (x, .9, alto + 1.5)], .025, hierro, "parante")
    cable((-5.6, .9, alto + 1.42), (-1.6, .9, alto + 1.42), .12, .006, negro)
    x = -5.3
    while x < -2.2:
        w, h = azar.uniform(.42, .8), azar.uniform(.5, .85)
        cortina(x, x + w, alto + 1.36 - h, alto + 1.36, .9, azar.choice(telas), 1.5)
        x += w + azar.uniform(.08, .2)
    # poste con transformador y sus cables, delante de la vereda
    px, py = -9.4, -1.6
    bpy.ops.mesh.primitive_cone_add(vertices=32, radius1=.2, radius2=.12, depth=14.5, location=(px, py, 7.25))
    bpy.context.object.data.materials.append(poste)
    bpy.ops.object.shade_smooth()
    gris = material("transformador", (.42, .45, .46), .5, .3)
    bpy.ops.mesh.primitive_cylinder_add(vertices=48, radius=.34, depth=.95, location=(px + .56, py, 9.7))
    bpy.context.object.data.materials.append(gris)
    bpy.ops.object.shade_smooth()
    for k in (-.16, .16):
        tubo([(px + .56 + k, py, 10.15), (px + .56 + k * 1.2, py, 10.5)], .035, maceta, "aislador")
        cable((px + .56 + k * 1.2, py, 10.5), (px + k * 4, py, 12.9), -.05, .008, negro)
    caja("cruceta", (px, py - .12, 12.8), (2.2, .1, .12), aluminio, .01)
    for k in (-1, 0, 1):
        bpy.ops.mesh.primitive_cylinder_add(vertices=20, radius=.05, depth=.22, location=(px + k * .95, py - .12, 12.97))
        bpy.context.object.data.materials.append(maceta)
        cable((px + k * .95, py - .12, 13.07), (18, py + k * .5 - .12, 13.6 + k * .1), 1.0, .012, negro)
        cable((px + k * .95, py - .12, 13.07), (-32, py + k * .5 - .12, 13.4 + k * .1), 1.5, .012, negro)
    for i, z in enumerate((8.6, 8.35, 8.1, 7.85)):
        cable((px, py, z), (-32, py, z + .3), 1.2 + i * .14, .014, negro)
    # las acometidas llegan a la columna de la esquina, sin tapar ventanas
    for z, llega in ((8.6, 9.25), (8.35, 6.5), (8.1, 3.75)):
        cable((px, py, z), (-ancho / 2, -.2, llega), .3, .012, negro)
    tubo([(-ancho / 2, -.2, 9.3), (-ancho / 2, -.2, 2.2)], .022, negro, "bajante")
    for z in (8.2, 5.4, 2.7):
        caja("medidor", (-ancho / 2, -.22, z), (.2, .12, .28), gris, .01)
    # vereda
    caja("vereda", (0, -1.4, -.08), (90, 3.2, .16), concreto)

    # luz del final de la tarde: cielo azul arriba y el último sol bajo, de lado
    mundo = bpy.data.worlds.new("cielo")
    bpy.context.scene.world = mundo
    mundo.use_nodes = True
    mundo.node_tree.nodes["Background"].inputs[0].default_value = (.24, .33, .52, 1)
    mundo.node_tree.nodes["Background"].inputs[1].default_value = .42
    sol = bpy.data.lights.new("sol", "SUN")
    sol.energy, sol.color, sol.angle = .95, (1, .60, .38), math.radians(5)
    os = bpy.data.objects.new("sol", sol)
    os.rotation_euler = (math.radians(74), 0, math.radians(-52))
    bpy.context.collection.objects.link(os)

    cam = bpy.data.cameras.new("camara")
    cam.type = "ORTHO"
    oc = bpy.data.objects.new("camara", cam)
    bpy.context.collection.objects.link(oc)
    bpy.context.scene.camera = oc
    vista = {"x0": -20.6, "x1": 8.1, "z0": -0.15, "z1": alto + 2.1}
    cam.ortho_scale = vista["x1"] - vista["x0"]
    oc.location = ((vista["x0"] + vista["x1"]) / 2, -30, (vista["z0"] + vista["z1"]) / 2)
    oc.rotation_euler = (math.radians(90), 0, 0)
    return luces, cuadros, vista


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--salida", required=True)
    p.add_argument("--ancho", type=int, default=2400)
    p.add_argument("--muestras", type=int, default=64)
    a = p.parse_args()
    salida = pathlib.Path(a.salida)
    salida.mkdir(parents=True, exist_ok=True)
    luces, cuadros, v = armar()
    e = bpy.context.scene
    e.render.engine = "CYCLES"
    e.cycles.device = "CPU"
    e.cycles.samples = a.muestras
    e.cycles.use_denoising = True
    e.cycles.max_bounces = 6
    e.render.film_transparent = True
    e.render.resolution_x = a.ancho
    e.render.resolution_y = round(a.ancho * (v["z1"] - v["z0"]) / (v["x1"] - v["x0"]))
    e.render.image_settings.file_format = "PNG"
    e.render.image_settings.color_mode = "RGBA"
    e.view_settings.view_transform = "AgX"
    e.view_settings.look = "AgX - Medium High Contrast"
    e.view_settings.exposure = 0.7
    for nombre, prendida in (("prendida", True), ("cortada", False)):
        for luz, bola in luces:
            luz.hide_render = not prendida
            bola.hide_render = not prendida
        e.render.filepath = str(salida / f"{nombre}.png")
        bpy.ops.render.render(write_still=True)
    # Dónde está cada módulo, en porcentaje de la imagen, para recortar en la web.
    ancho, alto = v["x1"] - v["x0"], v["z1"] - v["z0"]
    datos = [{
        "hora": c["hora"],
        "x": round((c["x"] - VENTANA_X / 2 - v["x0"]) / ancho * 100, 3),
        "y": round((v["z1"] - c["z"] - VENTANA_Z / 2) / alto * 100, 3),
    } for c in cuadros]
    (salida / "ventanas.json").write_text(json.dumps({
        "proporcion": round(ancho / alto, 5),
        "ventana": [round(VENTANA_X / ancho * 100, 3), round(VENTANA_Z / alto * 100, 3)],
        "modulo": [round(MODULO_X / ancho * 100, 3), round(MODULO_Z / alto * 100, 3)],
        "ventanas": datos,
    }, indent=1) + "\n")


main()
