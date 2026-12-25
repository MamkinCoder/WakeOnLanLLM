import colorsys
import math
import os
import time

from openrgb import OpenRGBClient
from openrgb.utils import RGBColor

STATE_FILE = os.path.expanduser("~/lab-rgb/state")
N = 30
BLUE = (0x00, 0x88, 0xFF)
ORANGE = (0xFF, 0x88, 0x00)
GREEN = (0x00, 0xC8, 0x64)
PERIOD = 12.0
BREATH = 8.0
XFADE = 1.0
FPS = 10.0
IDLE_MIN, IDLE_MAX = 0.20, 0.40
THINK_MIN, THINK_MAX = 0.30, 1.00
SWEEP = 2.0
SWEEP_SIGMA = 3.0


def clamp(v):
    return max(0.0, min(1.0, v))


def read_state():
    try:
        with open(STATE_FILE) as f:
            s = f.read().strip()
        return s if s in ("idle", "thinking", "generating", "completed") else "idle"
    except OSError:
        return "idle"


def main():
    client = OpenRGBClient("127.0.0.1", 6742)
    dev = next(d for d in client.devices if "MS-7C94" in d.name or "MAG B550M" in d.name)
    zone = next(z for z in dev.zones if z.name == "JRAINBOW1")
    if len(zone.leds) != N:
        zone.resize(N)
    dev.set_mode("Direct")
    h0 = colorsys.rgb_to_hsv(ORANGE[0] / 255, ORANGE[1] / 255, ORANGE[2] / 255)[0]
    h1 = colorsys.rgb_to_hsv(BLUE[0] / 255, BLUE[1] / 255, BLUE[2] / 255)[0]
    frame = 1.0 / FPS
    t0 = time.monotonic()
    last = t0
    cur = [[0.0, 0.0, 0.0] for _ in range(N)]
    requested = None
    state_t = t0
    base = None

    def target(state, t, t_s):
        cols = []
        for i in range(N):
            w = 0.5 + 0.5 * math.cos(2 * math.pi * (i / N + t / PERIOD))
            if state == "idle":
                w = 0.5 + 0.5 * math.cos(2 * math.pi * i / N)
                v = IDLE_MIN + (IDLE_MAX - IDLE_MIN) * (0.5 + 0.5 * math.sin(2 * math.pi * t / BREATH))
                r, g, b = colorsys.hsv_to_rgb(h0 + (h1 - h0) * w, 1.0, v)
            elif state == "thinking":
                v = THINK_MIN + (THINK_MAX - THINK_MIN) * w
                r, g, b = colorsys.hsv_to_rgb(h1, 1.0, v)
            elif state == "generating":
                r, g, b = colorsys.hsv_to_rgb(h0 + (h1 - h0) * w, 1.0, 1.0)
            else:
                p = t_s / SWEEP * N
                k = math.exp(-((i - p) ** 2) / (2 * SWEEP_SIGMA ** 2))
                gr, gg, gb = colorsys.hsv_to_rgb(colorsys.rgb_to_hsv(GREEN[0] / 255, GREEN[1] / 255, GREEN[2] / 255)[0], 1.0, 1.0)
                r = base[i][0] + (gr - base[i][0]) * k
                g = base[i][1] + (gg - base[i][1]) * k
                b = base[i][2] + (gb - base[i][2]) * k
                cols.append([r, g, b])
                continue
            cols.append([r * 255, g * 255, b * 255])
        return cols

    while True:
        t = time.monotonic() - t0
        state = read_state()
        if state != requested:
            requested = state
            state_t = t
            if state == "completed":
                base = [row[:] for row in cur]
        if requested == "completed" and t - state_t > SWEEP:
            requested = "idle"
            state_t = t
        u = clamp((t - state_t) / XFADE)
        tgt = target(requested, t, t - state_t)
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
