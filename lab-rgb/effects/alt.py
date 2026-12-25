import time

from openrgb import OpenRGBClient
from openrgb.utils import RGBColor

BLUE = RGBColor(0x00, 0x88, 0xFF)
ORANGE = RGBColor(0xFF, 0x88, 0x00)


def main():
    client = OpenRGBClient("127.0.0.1", 6742)
    dev = next(d for d in client.devices if "MS-7C94" in d.name or "MAG B550M" in d.name)
    zone = next(z for z in dev.zones if z.name == "JRAINBOW1")
    if len(zone.leds) != 30:
        zone.resize(30)
    dev.set_mode("Direct")
    print("zone leds:", len(zone.leds), "mode:", dev.modes[dev.active_mode].name, flush=True)
    color = BLUE
    while True:
        try:
            zone.set_colors([color] * 30)
        except Exception as e:
            print("set_colors failed:", e, flush=True)
        print(time.strftime("%H:%M:%S"), "blue" if color is BLUE else "orange", flush=True)
        color = ORANGE if color is BLUE else BLUE
        time.sleep(1.0)


if __name__ == "__main__":
    main()
