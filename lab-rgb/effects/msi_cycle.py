import time

import hid

PATH = b"1-8:1.0"
N = 30
SEQ = ((0xFF, 0x00, 0x00), (0x00, 0xFF, 0x00), (0x00, 0x00, 0xFF))


def main():
    dev = hid.device()
    dev.open_path(PATH)
    t0 = time.time()
    while True:
        t = time.time() - t0
        c = SEQ[int(t / 2) % 3]
        for i in range(N):
            dev.send_feature_report(bytes([1, 2, 64, i + 1, c[0], c[1], c[2], 236 if i == N - 1 else 0]))
        time.sleep(0.2)


if __name__ == "__main__":
    main()
