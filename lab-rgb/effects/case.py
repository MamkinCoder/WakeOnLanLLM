import colorsys
import json
import math
import os
import time

from openrgb import OpenRGBClient
from openrgb.utils import RGBColor

STATE_FILE = os.path.expanduser("~/lab-rgb/state")
TELEM = "/var/lib/radiance-idle/telemetry.json"
N = 30
BLUE = (0x00, 0x88, 0xFF)
ORANGE = (0xFF, 0x88, 0x00)
GREEN = (0x00, 0xC8, 0x64)
PERIOD_IDLE = 12.0
PERIOD_ACTIVE = 6.0
XFADE = 1.0
FPS = 10.0
EDGE = 0.2
FLASH_ON = 0.5
FLASH_OFF = 0.25
FLASH_COUNT = 3


def clamp(v):
    return max(0.0, min(1.0, v))


def read_state():
    try:
        with open(STATE_FILE) as f:
            s = f.read().strip()
    except OSError:
        s = "auto"
    if s in ("idle", "thinking", "generating", "completed"):
        return s
    try:
        with open(TELEM) as f:
            s = json.load(f)["state"]
    except (OSError, ValueError, KeyError):
        return "idle"
    return {"loading": "idle", "completed_pending": "idle", "prefill": "thinking"}.get(s, s)


def main():
    client = OpenRGBClient("127.0.0.1", 6742)
    dev = next(d for d in client.devices if "MS-7C94" in d.name or "MAG B550M" in d.name)
    zone = next(z for z in dev.zones if z.name == "JRAINBOW1")
    if len(zone.leds) != N:
        zone.resize(N)
    dev.set_mode("Direct")
    hues = {
        "blue": colorsys.rgb_to_hsv(BLUE[0] / 255, BLUE[1] / 255, BLUE[2] / 255)[0],
        "orange": colorsys.rgb_to_hsv(ORANGE[0] / 255, ORANGE[1] / 255, ORANGE[2] / 255)[0],
    }
    h0, h1 = hues["orange"], hues["blue"]
    gh = colorsys.rgb_to_hsv(GREEN[0] / 255, GREEN[1] / 255, GREEN[2] / 255)[0]
    gr, gg, gb = colorsys.hsv_to_rgb(gh, 1.0, 1.0)
    frame = 1.0 / FPS
    t0 = time.monotonic()
    last = t0
    cur = [[0.0, 0.0, 0.0] for _ in range(N)]
    requested = "idle"
    state_t = t0
    flashing = False
    flash_t = 0.0
    last_mtime = None

    def target(state, t, t_s):
        cols = []
        period = PERIOD_IDLE if state == "idle" else PERIOD_ACTIVE
        for i in range(N):
            c = math.cos(2 * math.pi * (i / N + t / period))
            if state == "idle":
                w = 0.5 + 0.5 * c
                r, g, b = colorsys.hsv_to_rgb(h0 + (h1 - h0) * w, 1.0, 1.0)
            elif state in ("thinking", "generating"):
                v = clamp(c / EDGE)
                r, g, b = colorsys.hsv_to_rgb(hues["blue" if state == "thinking" else "orange"], 1.0, v)
            else:
                cyc = int(t_s / (FLASH_ON + FLASH_OFF))
                lit = cyc < FLASH_COUNT and (t_s - cyc * (FLASH_ON + FLASH_OFF)) < FLASH_ON
                r, g, b = (gr, gg, gb) if lit else (0.0, 0.0, 0.0)
            cols.append([r * 255, g * 255, b * 255])
        return cols

    while True:
        t = time.monotonic() - t0
        st = read_state()
        if st != requested:
            if st == "completed" and not flashing:
                flashing = True
                flash_t = t
                state_t = t - XFADE
                cur = target("completed", t, 0.0)
                print("flash start", flush=True)
            else:
                flashing = False
                requested = st
                state_t = t
        if flashing and t - flash_t > FLASH_COUNT * (FLASH_ON + FLASH_OFF):
            flashing = False
            state_t = t
            requested = st
            print("flash end", flush=True)
        state = "completed" if flashing else requested
        u = clamp((t - state_t) / XFADE)
        tgt = target(state, t, t - (flash_t if flashing else state_t))
        for i in range(N):
            for c in range(3):
                cur[i][c] += (tgt[i][c] - cur[i][c]) * u
        cols = [RGBColor(int(cur[i][0]), int(cur[i][1]), int(cur[i][2])) for i in range(N)]
        try:
            zone.set_colors(cols)
        except Exception as e:
            print("set_colors failed:", e, flush=True)
        time.sleep(max(0.0, frame - (time.monotonic() - last)))
        last = time.monotonic()


if __name__ == "__main__":
    main()
