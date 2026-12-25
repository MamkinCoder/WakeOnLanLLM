import math
import time

import hid

PATH = b"1-8:1.0"
N = 30
PERIOD = 12.0
FPS = 5
COLORS = ((0xFF, 0x30, 0x00), (0x00, 0xFF, 0x00))
BRIGHT = 1.0
SHIMMER = 0.05


def clamp(v):
    return max(0, min(255, int(v)))


def main():
    dev = hid.device()
    dev.open_path(PATH)
    frame = 1.0 / FPS
    t0 = time.time()
    while True:
        t = time.time() - t0
        for i in range(N):
            w = 0.5 + 0.5 * math.cos(4 * math.pi * (i / N + t / PERIOD))
            m = 1 + SHIMMER * math.sin(2 * math.pi * t / 7 + i * 0.9)
            r = clamp((COLORS[0][0] + (COLORS[1][0] - COLORS[0][0]) * w) * BRIGHT * m)
            g = clamp((COLORS[0][1] + (COLORS[1][1] - COLORS[0][1]) * w) * BRIGHT * m)
            b = clamp((COLORS[0][2] + (COLORS[1][2] - COLORS[0][2]) * w) * BRIGHT * m)
            dev.send_feature_report(bytes([1, 2, 64, i + 1, r, g, b, 236]))
            time.sleep(0.015)
        time.sleep(max(0.0, frame - (time.time() - t)))


if __name__ == "__main__":
    main()
