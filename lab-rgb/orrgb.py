import socket
import struct

MAGIC = b"ORGB"
ID_COUNT, ID_DATA, ID_ACK = 0, 1, 10
ID_PROTO, ID_CLIENT_NAME = 40, 50
ID_SET_CUSTOM_MODE, ID_UPDATE_ZONE_LEDS = 1100, 1051
ID_CONFIGURE_ZONE = 1003


class Zone:
    def __init__(self, name, leds):
        self.name, self.leds = name, leds


class Device:
    def __init__(self, uid, name, zones):
        self.uid, self.name, self.zones = uid, name, zones


class _R:
    def __init__(self, b, proto):
        self.b, self.p, self.i = b, proto, 0

    def u(self, fmt):
        v = struct.unpack_from(fmt, self.b, self.i)
        self.i += struct.calcsize(fmt)
        return v[0] if len(v) == 1 else v

    def s(self):
        n = self.u("<H")
        v = self.b[self.i:self.i + n]
        self.i += n
        return v.rstrip(b"\0").decode()

    def mode(self):
        self.s()
        if self.p < 6:
            self.u("<I")
        self.u("<III")
        if self.p >= 3:
            self.u("<II")
        self.u("<III")
        if self.p >= 3:
            self.u("<I")
        self.u("<II")
        nc = self.u("<H")
        self.u("<%dI" % nc) if nc else None

    def zone(self):
        name = self.s()
        self.u("<i")
        _, _, self.leds_count = self.u("<III")
        ml = self.u("<H")
        if ml:
            h, w = self.u("<II")
            self.u("<%dI" % ((ml - 8) // 4))
        if self.p >= 4:
            ns = self.u("<H")
            for _ in range(ns):
                self.u("<II")
                if self.p >= 6:
                    sm = self.u("<H")
                    if sm:
                        h, w = self.u("<II")
                        self.u("<%dI" % ((sm - 8) // 4))
                self.u("<I")
        if self.p >= 5:
            self.u("<I")
        if self.p >= 6:
            self.u("<i")
            nm = self.u("<H")
            for _ in range(nm):
                self.mode()
            self.s()
        return Zone(name, self.leds_count)

    def device(self, uid):
        self.u("<i")
        name = self.s()
        self.s()
        self.s()
        self.s()
        self.s()
        self.s()
        nm = self.u("<H")
        self.u("<i")
        for _ in range(nm):
            self.mode()
        nz = self.u("<H")
        zones = [self.zone() for _ in range(nz)]
        nl = self.u("<H")
        for _ in range(nl):
            self.s()
            if self.p < 6:
                self.u("<I")
        nc = self.u("<H")
        self.u("<%dI" % nc) if nc else None
        if self.p >= 5:
            nn = self.u("<H")
            for _ in range(nn):
                self.s()
            self.u("<I")
        if self.p >= 6:
            self.s()
            cl = self.u("<I")
            self.i += cl
        return Device(uid, name, zones)


class Client:
    def __init__(self, host="127.0.0.1", port=6742, name="lab-rgb", max_proto=6):
        self.s = socket.create_connection((host, port), timeout=5)
        self.buf = b""
        self.proto = self._negotiate(max_proto)
        self._send(0, ID_CLIENT_NAME, name.encode() + b"\0")
        self.devices = self._refresh()

    def _negotiate(self, proto):
        self._send(0, ID_PROTO, struct.pack("<I", proto))
        self.s.settimeout(1.0)
        try:
            _, payload = self._packet()
            return struct.unpack("<I", payload)[0] if payload else 0
        except socket.timeout:
            return 0
        finally:
            self.s.settimeout(5)

    def _send(self, dev, pid, data=b""):
        self.s.sendall(MAGIC + struct.pack("<III", dev, pid, len(data)) + data)

    def _packet(self):
        hdr = self._readn(16)
        _, dev, pid, size = struct.unpack("<4sIII", hdr)
        return pid, (self._readn(size) if size else b"")

    def _readn(self, n):
        buf = b""
        while len(buf) < n:
            chunk = self.s.recv(n - len(buf))
            if not chunk:
                raise ConnectionError("sdk server closed")
            buf += chunk
        return buf

    def _request(self, dev, pid, data=b""):
        self._send(dev, pid, data)
        while True:
            p, payload = self._packet()
            if p == pid:
                return payload

    def _refresh(self):
        payload = self._request(0, ID_COUNT)
        count = struct.unpack_from("<I", payload)[0]
        ids = struct.unpack_from("<%dI" % count, payload, 4) if self.proto >= 6 else range(count)
        devices = {}
        for uid in ids:
            payload = self._request(uid, ID_DATA, struct.pack("<I", self.proto) if self.proto else b"")
            try:
                devices[uid] = _R(payload[4:], self.proto).device(uid)
            except Exception:
                devices[uid] = Device(uid, "?", [])
        return devices

    def configure_zone(self, uid, zi, name, ztype, leds_min, leds_max, leds_count, flags=0x103E):
        zb = struct.pack("<H%ds" % (len(name) + 1), len(name) + 1, name + b"\0")
        zb += struct.pack("<iIII", ztype, leds_min, leds_max, leds_count)
        zb += struct.pack("<H", 0)
        zb += struct.pack("<H", 0)
        zb += struct.pack("<I", flags)
        zb += struct.pack("<i", -1)
        zb += struct.pack("<H", 0)
        zb += struct.pack("<H", 0)
        self._send(uid, ID_CONFIGURE_ZONE, struct.pack("<I", 8 + len(zb)) + struct.pack("<I", zi) + zb)

    def drain(self):
        self.s.settimeout(None)
        while True:
            try:
                chunk = self.s.recv(65536, socket.MSG_DONTWAIT)
            except BlockingIOError:
                return
            if not chunk:
                raise ConnectionError("sdk server closed")
            self.buf += chunk
            while len(self.buf) >= 16:
                _, _, _, size = struct.unpack_from("<4sIII", self.buf)
                if len(self.buf) < 16 + size:
                    break
                self.buf = self.buf[16 + size:]

    def set_custom(self, uid):
        self._send(uid, ID_SET_CUSTOM_MODE)

    def update_zone(self, uid, zone_idx, colors):
        body = struct.pack("<IIH", 10 + 4 * len(colors), zone_idx, len(colors))
        body += struct.pack("<%dI" % len(colors), *colors)
        self._send(uid, ID_UPDATE_ZONE_LEDS, body)
