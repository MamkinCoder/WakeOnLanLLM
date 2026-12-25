import math
import time

from openrgb import OpenRGBClient
from openrgb.utils import RGBColor

DEVICE_MATCH = ("MS-7C94", "MAG B550M")
ZONE_MATCH = "JRAINBOW1"
N = 30
PERIOD = 12.0
FPS = 5
COLORS = ((0xFF, 0x30, 0x00), (0x00, 0xFF, 0x00))
BRIGHT = 1.0
SHIMMER = 0.05


def clamp(v):
    return max(0, min(255, int(v)))


def main():
    client = OpenRGBClient("127.0.0.1", 6742)
    dev = None
    for d in client.devices:
        if any(m in d.name for m in DEVICE_MATCH):
            dev = d
    if dev is None:
        raise SystemExit("motherboard not found")
    zone = next(z for z in dev.zones if ZONE_MATCH in z.name)
    print("modes:", [m.name for m in dev.modes], flush=True)
    if "Custom" in [m.name for m in dev.modes]:
        dev.set_mode("Custom")
    if len(zone.leds) < N:
        zone.resize(N)
    frame = 1.0 / FPS
    t0 = time.time()
    while True:
        t = time.time() - t0
        cols = []
        for i in range(N):
            w = 0.5 + 0.5 * math.cos(4 * math.pi * (i / N + t / PERIOD))
            m = 1 + SHIMMER * math.sin(2 * math.pi * t / 7 + i * 0.9)
            r = clamp((COLORS[0][0] + (COLORS[1][0] - COLORS[0][0]) * w) * BRIGHT * m)
            g = clamp((COLORS[0][1] + (COLORS[1][1] - COLORS[0][1]) * w) * BRIGHT * m)
            b = clamp((COLORS[0][2] + (COLORS[1][2] - COLORS[0][2]) * w) * BRIGHT * m)
            cols.append(RGBColor(r, g, b))
        zone.set_colors(cols)
        time.sleep(max(0.0, frame - (time.time() - t)))


if __name__ == "__main__":
    main()
