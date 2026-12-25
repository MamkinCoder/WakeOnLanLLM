import math
import socket
import struct
import sys
import time

sys.path.insert(0, "/home/ya/lab-rgb")
from orrgb import Client

DEVICE_MATCH = "MS-7C94"
ZONE_MATCH = "JRAINBOW1"
ZONE_LEDS = 30
PERIOD = 12.0
FPS = 5
COLORS = ((0xFF, 0x30, 0x00), (0x00, 0xFF, 0x00))
BRIGHT = 1.0
SHIMMER = 0.05


def clamp(v):
    return max(0, min(255, int(v)))


def main():
    client = None
    for _ in range(15):
        try:
            client = Client()
            break
        except Exception:
            time.sleep(1)
    if client is None:
        raise SystemExit("sdk server unreachable")
    target = None
    for _ in range(10):
        for dev in client.devices.values():
            if DEVICE_MATCH in dev.name or "MAG B550M" in dev.name:
                for zi, zone in enumerate(dev.zones):
                    if ZONE_MATCH in zone.name:
                        target = (dev.uid, zi, zone.leds)
        if target:
            break
        time.sleep(1)
        try:
            client.devices = client._refresh()
        except Exception:
            pass
    if target is None:
        raise SystemExit("JRAINBOW1 zone not found")
    uid, zi, n = target
    n = n or ZONE_LEDS
    client.configure_zone(uid, zi, ZONE_MATCH.encode(), 1, n, 200, n)
    client.set_custom(uid)
    client.update_zone(uid, zi, [COLORS[0][2] << 16 | COLORS[0][1] << 8 | COLORS[0][0]] * n)
    client.s.settimeout(1.0)
    try:
        while True:
            p, payload = client._packet()
            if p == 10:
                print("ack", struct.unpack_from("<I", payload)[0], "status", struct.unpack_from("<I", payload, 4)[0], flush=True)
    except socket.timeout:
        pass
    client.s.settimeout(5)
    frame = 1.0 / FPS
    t0 = time.time()
    while True:
        t = time.time() - t0
        cols = []
        if t < 12:
            seq = ((0xFF, 0x00, 0x00), (0x00, 0xFF, 0x00), (0x00, 0x00, 0xFF), (0xFF, 0xFF, 0xFF), (0xFF, 0x30, 0x00), (0x00, 0xFF, 0x00))
            c = seq[int(t) % len(seq)]
            cols = [c[2] << 16 | c[1] << 8 | c[0]] * n
        else:
            for i in range(n):
                w = 0.5 + 0.5 * math.cos(4 * math.pi * (i / n + t / PERIOD))
                m = 1 + SHIMMER * math.sin(2 * math.pi * t / 7 + i * 0.9)
                r = clamp((COLORS[0][0] + (COLORS[1][0] - COLORS[0][0]) * w) * BRIGHT * m)
                g = clamp((COLORS[0][1] + (COLORS[1][1] - COLORS[0][1]) * w) * BRIGHT * m)
                b = clamp((COLORS[0][2] + (COLORS[1][2] - COLORS[0][2]) * w) * BRIGHT * m)
                cols.append(b << 16 | g << 8 | r)
        client.update_zone(uid, zi, cols)
        client.drain()
        time.sleep(max(0.0, frame - (time.time() - t)))


if __name__ == "__main__":
    main()
