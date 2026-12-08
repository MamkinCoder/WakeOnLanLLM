import glob
import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


def number(path):
    try:
        return int(Path(path).read_text().strip())
    except (OSError, ValueError):
        return None


def collect():
    mem = {}
    for line in Path('/proc/meminfo').read_text().splitlines():
        key, value = line.split(':', 1)
        if key in ('MemTotal', 'MemAvailable'):
            mem[key] = int(value.split()[0]) * 1024
    total = mem.get('MemTotal')
    available = mem.get('MemAvailable')
    result = {'ram_total': total, 'ram_used': total - available if total is not None and available is not None else None, 'load_1m': os.getloadavg()[0], 'cpu_cores': os.cpu_count(), 'uptime_seconds': int(float(Path('/proc/uptime').read_text().split()[0]))}
    for device in glob.glob('/sys/class/drm/card[0-9]*/device'):
        try:
            if Path(device, 'vendor').read_text().strip() != '0x1002':
                continue
        except OSError:
            continue
        result['gpu_busy'] = number(Path(device, 'gpu_busy_percent'))
        result['vram_used'] = number(Path(device, 'mem_info_vram_used'))
        result['vram_total'] = number(Path(device, 'mem_info_vram_total'))
        break
    return result


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != '/stats':
            self.send_error(404)
            return
        try:
            data = json.dumps(collect()).encode()
        except (OSError, ValueError):
            self.send_error(503)
            return
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(data)))
        self.send_header('Cache-Control', 'no-store')
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, format, *args):
        pass


if __name__ == '__main__':
    ThreadingHTTPServer(('0.0.0.0', 8082), Handler).serve_forever()
