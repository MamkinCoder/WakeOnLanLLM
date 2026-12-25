import colorsys
import math
import time

from openrgb import OpenRGBClient
from openrgb.utils import RGBColor

N = 30
ORANGE = (0xFF, 0x88, 0x00)
BLUE = (0x00, 0x88, 0xFF)
PERIOD = 12.0
FPS = 10.0
BRIGHT = 1.0


def clamp(v):
    return max(0, min(255, int(v)))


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
    t0 = time.time()
    while True:
        t = time.time() - t0
        cols = []
        for i in range(N):
            w = 0.5 + 0.5 * math.cos(4 * math.pi * (i / N + t / PERIOD))
            h = h0 + (h1 - h0) * w
            r, g, b = colorsys.hsv_to_rgb(h, 1.0, BRIGHT)
            cols.append(RGBColor(clamp(r * 255), clamp(g * 255), clamp(b * 255)))
        try:
            zone.set_colors(cols)
        except Exception as e:
            print("set_colors failed:", e, flush=True)
        time.sleep(max(0.0, frame - (time.time() - t)))


if __name__ == "__main__":
    main()
