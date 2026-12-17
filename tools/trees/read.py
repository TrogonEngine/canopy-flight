"""Read the tightly packed accessors in these four Poly Haven glTF files."""

import json

import numpy as np


def load(name):
    d = json.load(open(name + "_1k.gltf"))
    raw = open(name + ".bin", "rb").read()

    def get(i, n):
        a = d["accessors"][i]
        v = d["bufferViews"][a["bufferView"]]
        return np.frombuffer(
            raw,
            {5125: "<u4", 5123: "<u2", 5126: "<f4"}[a["componentType"]],
            a["count"] * (n if a["type"] != "SCALAR" else 1),
            offset=v.get("byteOffset", 0) + a.get("byteOffset", 0),
        ).reshape(-1, n)

    return {
        d["materials"][p["material"]]["name"]: (
            get(p["attributes"]["POSITION"], 3),
            get(p["attributes"]["NORMAL"], 3),
            get(p["attributes"]["TEXCOORD_0"], 2),
            get(p["indices"], 3),
        )
        for m in d["meshes"]
        for p in m["primitives"]
    }
