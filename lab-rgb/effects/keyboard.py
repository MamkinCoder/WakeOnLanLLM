import colorsys
import json
import math
import os
import random
import sys
import time
import urllib.request

from openrgb import OpenRGBClient
from openrgb.utils import RGBColor

TELEM = "/var/lib/radiance-idle/telemetry.json"
GPU_URL = "http://localhost:8082/stats"
BLUE = (0x00, 0x88, 0xFF)
ORANGE = (0xFF, 0x88, 0x00)
GREEN = (0x00, 0xC8, 0x64)
RED = (0xFF, 0x30, 0x30)
DIM = (0x0A, 0x16, 0x23)
FPS = 3.0
FADE = 0.45
TYPE_MIN, TYPE_MAX = 3.0, 10.0
TPS_MAX = 200.0
GPU_KEYS = 12
TPS_KEYS = 14
THINK_REV = 2.4
GEN_REV = 0.6
DONE_REV = 1.2
PREVIEW = "--preview" in sys.argv
FORCE = {}
if "--state" in sys.argv:
    FORCE["state"] = sys.argv[sys.argv.index("--state") + 1]
if "--gpu" in sys.argv:
    FORCE["gpu"] = float(sys.argv[sys.argv.index("--gpu") + 1])
if "--ctx" in sys.argv:
    FORCE["ctx"] = float(sys.argv[sys.argv.index("--ctx") + 1])
if "--tps" in sys.argv:
    FORCE["tps"] = float(sys.argv[sys.argv.index("--tps") + 1])
if "--esc" in sys.argv:
    FORCE["esc"] = sys.argv[sys.argv.index("--esc") + 1]
if "--static" in sys.argv:
    FORCE["static"] = True
if "--red" in sys.argv:
    FORCE["red"] = True
if "--chunk" in sys.argv:
    FORCE["chunk"] = tuple(int(x) for x in sys.argv[sys.argv.index("--chunk") + 1].split("-"))

ESC = "Key: Escape"
FKEYS = [f"Key: F{i}" for i in range(1, 13)]
NUMS = ["Key: `", "Key: 1", "Key: 2", "Key: 3", "Key: 4", "Key: 5", "Key: 6", "Key: 7", "Key: 8", "Key: 9", "Key: 0", "Key: -", "Key: =", "Key: Backspace"]
CLUSTER = ["Key: Home", "Key: Page Down", "Key: End", "Key: Print Screen", "Key: Delete", "Key: Page Up"]
ARROWS = ["Key: Up Arrow", "Key: Right Arrow", "Key: Down Arrow", "Key: Left Arrow"]


def mix(a, b, t):
    return tuple(a[i] + (b[i] - a[i]) * t for i in range(3))


def read_telem():
    if PREVIEW:
        return preview_telem()
    try:
        with open(TELEM) as f:
            return json.load(f)
    except (OSError, ValueError):
        return {"state": "idle", "health": False, "reason_tps": 0.0, "content_tps": 0.0, "prompt_tokens": 0, "ctx_limit": 0, "chars": ""}


_p_state = "idle"
_p_t = 0.0


def preview_telem():
    global _p_state, _p_t
    now = time.time()
    if now - _p_t > 6.0:
        _p_t = now
        _p_state = {"idle": "thinking", "thinking": "generating", "generating": "generating", "completed_pending": "idle", "completed": "idle", "prefill": "thinking", "loading": "idle"}.get(_p_state, "idle")
    tps = 0.0 if _p_state == "idle" else (60.0 if _p_state == "thinking" else 130.0)
    return {
        "state": _p_state,
        "health": True,
        "reason_tps": tps if _p_state == "thinking" else 0.0,
        "content_tps": tps if _p_state == "generating" else 0.0,
        "prompt_tokens": int(40000 + 2000 * math.sin(now / 7)),
        "ctx_limit": 262144,
        "chars": "the reactor hums softly while the model thinks " * 4,
        "gpu": int(30 + 30 * math.sin(now / 5)),
    }


def gpu_util():
    if PREVIEW:
        return float(read_telem().get("gpu", 0))
    try:
        with urllib.request.urlopen(GPU_URL, timeout=1) as r:
            return float(json.load(r)["gpu_busy"])
    except Exception:
        return -1.0


def key_map(zone):
    return {led.name: i for i, led in enumerate(zone.leds)}


def main():
    client = OpenRGBClient("127.0.0.1", 6742)
    dev = next(d for d in client.devices if "Keychron" in d.name)
    dev.set_mode("Custom")
    zone = dev.zones[0]
    n = len(zone.leds)
    km = key_map(zone)
    reserved = set([ESC] + FKEYS + [k for k in NUMS if k in km] + CLUSTER + ARROWS)
    nums_keys = [k for k in NUMS if k in km]
    typing_names_list = [led.name for led in zone.leds if led.name not in reserved]
    char_key = {}
    for led in zone.leds:
        name = led.name.removeprefix("Key: ")
        if len(name) == 1 and name not in reserved:
            char_key[name.lower()] = led.name
    cols = [list(DIM) for _ in range(n)]
    lit = {}
    acc = 0.0
    consumed = 0
    arrow_done_t = None
    last_state = None
    gpu_ema = -1.0
    t0 = time.monotonic()
    last = t0
    frame = 1.0 / FPS
    last_out = None

    while True:
        t = time.monotonic() - t0
        tel = read_telem()
        state = tel["state"]
        if "state" in FORCE:
            state = FORCE["state"]
        if "gpu" in FORCE:
            gpu_ema = FORCE["gpu"]
        if "ctx" in FORCE:
            tel = dict(tel)
            tel["ctx_limit"] = 262144
            tel["prompt_tokens"] = int(FORCE["ctx"] * 262144)
        if "tps" in FORCE:
            tel = dict(tel)
            tel["reason_tps"] = FORCE["tps"] if state == "thinking" else 0.0
            tel["content_tps"] = FORCE["tps"] if state == "generating" else 0.0
        if state == "completed" and last_state != "completed":
            arrow_done_t = t
        last_state = state
        if state == "completed_pending":
            state = "pending"

        gpu = gpu_util()
        if gpu >= 0:
            gpu_ema = gpu if gpu_ema < 0 else gpu_ema + (gpu - gpu_ema) * 0.2

        cols = [list(DIM) for _ in range(n)]

        if tel.get("health"):
            cols[km[ESC]] = list(GREEN)
        else:
            cols[km[ESC]] = list(RED)
        if "esc" in FORCE:
            cols[km[ESC]] = tuple(float(x) for x in FORCE["esc"].split(","))

        if gpu_ema >= 0:
            pos = gpu_ema / 100 * GPU_KEYS
            for i in range(GPU_KEYS):
                b = max(0.0, min(1.0, pos - i))
                if b > 0:
                    cols[km[FKEYS[i]]] = [DIM[j] + (BLUE[j] - DIM[j]) * b for j in range(3)]

        tps = tel["reason_tps"] if state == "thinking" else tel["content_tps"] if state == "generating" else 0.0
        tcol = BLUE if state == "thinking" else ORANGE
        pos = tps / TPS_MAX * len(nums_keys)
        for i, k in enumerate(nums_keys):
            b = max(0.0, min(1.0, pos - i))
            if b > 0:
                cols[km[k]] = [DIM[j] + (tcol[j] - DIM[j]) * b for j in range(3)]

        if tel["ctx_limit"] > 0:
            frac = tel["prompt_tokens"] / tel["ctx_limit"]
            ccol = RED if frac >= 0.9 else ORANGE
            pos = frac * len(CLUSTER)
            for i, k in enumerate(CLUSTER):
                if k in km:
                    b = max(0.0, min(1.0, pos - i))
                    if b > 0:
                        cols[km[k]] = [DIM[j] + (ccol[j] - DIM[j]) * b for j in range(3)]

        head = None
        if state == "thinking":
            head = ((t / THINK_REV) % 1.0) * 4
            acol = BLUE
        elif state == "generating":
            head = ((t / GEN_REV) % 1.0) * 4
            acol = ORANGE
        elif arrow_done_t is not None and t - arrow_done_t < DONE_REV:
            head = ((t - arrow_done_t) / DONE_REV) * 4
            acol = GREEN
        if head is not None:
            for i in range(4):
                d = (head - i) % 4
                b = max(0.0, 1.0 - d / 1.5)
                if b > 0:
                    cols[km[ARROWS[i]]] = [DIM[j] + (acol[j] - DIM[j]) * b for j in range(3)]

        if state in ("thinking", "generating"):
            rate = max(TYPE_MIN, min(TYPE_MAX, tps / 120 * 7))
            acc += rate * frame
            chars = tel["chars"]
            while acc >= 1 and consumed < len(chars):
                acc -= 1
                ch = chars[consumed]
                consumed += 1
                targets = []
                lk = char_key.get(ch.lower())
                if lk:
                    targets.append(lk)
                if ch == " ":
                    targets.append("Key: Space")
                elif ch == "\n":
                    targets.append("Key: Enter (ISO)")
                elif ch == "\t":
                    targets.append("Key: Tab")
                if ch.isupper() and "Key: Left Shift" not in targets:
                    targets.append("Key: Left Shift")
                if random.random() < 0.15:
                    targets.append(random.choice(typing_names_list))
                for name in targets:
                    if name in km and name not in reserved:
                        lit[km[name]] = (t, tcol if state == "generating" else BLUE)
        elif state == "pending":
            acc = 0.0
        else:
            consumed = 0
            acc = 0.0

        for idx, (t_act, col) in list(lit.items()):
            b = 1.0 - (t - t_act) / FADE
            if b <= 0:
                del lit[idx]
                continue
            cols[idx] = [DIM[j] + (col[j] - DIM[j]) * b for j in range(3)]

        if FORCE.get("static"):
            lo, hi = FORCE.get("chunk", (0, n))
            for i in range(n):
                cols[i] = [255.0, 0.0, 0.0] if (FORCE.get("red") and lo <= i < hi) else [0.0, 0.0, 0.0]
            ecol = [255.0, 0.0, 0.0] if (lo <= km[ESC] < hi) else [0.0, 0.0, 0.0]
            if "esc" in FORCE:
                ecol = [float(x) for x in FORCE["esc"].split(",")]
            cols[km[ESC]] = ecol
        key = [(int(c[0]), int(c[1]), int(c[2])) for c in cols]
        if key != last_out:
            last_out = key
            out = [RGBColor(*k) for k in key]
            try:
                zone.set_colors(out)
            except Exception as e:
                print("set_colors failed:", e, flush=True)
        time.sleep(max(0.0, frame - (time.monotonic() - last)))
        last = time.monotonic()


if __name__ == "__main__":
    main()
