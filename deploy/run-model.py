import ctypes
import json
import mmap
import os
from pathlib import Path
import resource
import subprocess
import sys

config = Path("/var/lib/strata-idle/current.json").resolve(strict=True)
if config.name != "atomic.json":
    os.execv(sys.argv[1], sys.argv[1:])

root = Path("/mnt/models/pyre-test")
os.chdir(root)
profile = json.loads(config.read_text())
size = str(profile["context"])
base = "Qwen4-35B-A3B-Uncensored-AD-IQ2_XS-0000"
os.environ["LD_LIBRARY_PATH"] = str(root / "latest")
os.environ["LLAMA_QSA_COMPACT_INDEXER"] = "1"
args = [
    "latest/llama-server", "-m", base + "1-of-00002.gguf",
    "--chat-template-file", "template.jinja", "--jinja",
    "--alias", "qwen4-35b-a3b", "--host", "127.0.0.1", "--port", "8083",
    "--parallel", "1", "-c", size, "--fit-ctx", size, "--flash-attn", "on",
    "--lazy-mode", "off", "--cache-ram", "512", "--cache-prompt",
    "--no-mmproj", "--no-warmup", "--slots", "--metrics",
    "--model-draft", "dflash-Qwen4-35B-A3B-Q8_0.gguf",
    "--spec-type", "draft-dflash", "--spec-draft-n-max", "7",
    "--spec-draft-sampling", "probabilistic", *profile["args"],
]
with open(base + "2-of-00002.gguf", "rb") as table:
    libc = ctypes.CDLL(None, use_errno=True)
    libc.mmap.restype = ctypes.c_void_p
    size_bytes = ctypes.c_size_t(os.fstat(table.fileno()).st_size)
    address = libc.mmap(None, size_bytes, mmap.PROT_READ, mmap.MAP_SHARED, table.fileno(), 0)
    if address == ctypes.c_void_p(-1).value or libc.mlock(ctypes.c_void_p(address), size_bytes):
        raise OSError(ctypes.get_errno(), os.strerror(ctypes.get_errno()))
    resource.setrlimit(resource.RLIMIT_CORE, (0, 0))
    raise SystemExit(subprocess.call(args))
