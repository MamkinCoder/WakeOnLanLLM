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


def hwmon_for(name):
    for hw in glob.glob('/sys/class/hwmon/hwmon*'):
        try:
            if Path(hw, 'name').read_text().strip() == name:
                return hw
        except OSError:
            continue
    return None


def scaled(path, factor):
    value = number(path)
    return round(value / factor, 1) if value is not None else None


def collect():
    mem = {}
    for line in Path('/proc/meminfo').read_text().splitlines():
        key, value = line.split(':', 1)
        if key in ('MemTotal', 'MemAvailable'):
            mem[key] = int(value.split()[0]) * 1024
    total = mem.get('MemTotal')
    available = mem.get('MemAvailable')
    result = {'ram_total': total, 'ram_used': total - available if total is not None and available is not None else None, 'ram_available': available, 'load_1m': os.getloadavg()[0], 'cpu_cores': os.cpu_count(), 'uptime_seconds': int(float(Path('/proc/uptime').read_text().split()[0]))}
    cpu = hwmon_for('k10temp')
    if cpu:
        result['cpu_temp_c'] = scaled(cpu + '/temp1_input', 1000)
    result['cpu_clock_mhz'] = scaled('/sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq', 1000)
    for device in glob.glob('/sys/class/drm/card[0-9]*/device'):
        try:
            if Path(device, 'vendor').read_text().strip() != '0x1002':
                continue
        except OSError:
            continue
        result['gpu_busy'] = number(Path(device, 'gpu_busy_percent'))
        result['vram_used'] = number(Path(device, 'mem_info_vram_used'))
        result['vram_total'] = number(Path(device, 'mem_info_vram_total'))
        gpu = hwmon_for('amdgpu')
        if gpu:
            result['gpu_temp_c'] = scaled(gpu + '/temp1_input', 1000)
            result['gpu_junction_c'] = scaled(gpu + '/temp2_input', 1000)
            result['gpu_clock_mhz'] = scaled(gpu + '/freq1_input', 1000000)
            result['gpu_power_w'] = scaled(gpu + '/power1_average', 1000000)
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
