import json
from pathlib import Path

root = Path.cwd()
folder = root / "muse"
runtime = folder / "engine"
hip_vision = root / "muse-fast/release/strata-glimmer"
engine = hip_vision if hip_vision.is_file() else runtime / "strata-glimmer"
weights = Path("/mnt/models/muse-atomic")
model = weights / "Muse-Glimmer-1.5-30B-Uncensored-IQ3_S.gguf"
draft = weights / "dflash-Muse-Glimmer-1.5-30B-Q4_0.gguf"
vision = folder / "mmproj-Muse-Glimmer-1.5-30B-Uncensored-BF16.gguf"
for path in [engine, model, draft, vision, root / "control/serve/muse_kind.py"]:
    if not path.is_file():
        raise SystemExit(f"Missing {path}")
config = {
    "exe": str(engine),
    "args": ["--model", str(model), "--ctx", "262144", "--parallel", "1", "--kv", "auto",
             "--draft", str(draft), "--mmproj", str(vision), "--vision-mode",
             "gpu" if engine == hip_vision else "cpu"],
    "cwd": str(root / "control"),
    "tokenizer": str(folder / "tokenizer"),
    "model_name": "qwen4-35b-a3b",
    "arch": "muse-glimmer",
    "log": str(folder / "run.log"),
    "lib_dirs": ["/mnt/models/rocm-10.2.0/lib", str(runtime)],
    "port": 8083,
    "host": "127.0.0.1",
    "backend": "hip",
    "reasoning_effort": "low",
    "sampling": {"temperature": 1.0, "top_p": 0.95, "top_k": 64},
}
(root / "muse.json").write_text(json.dumps(config, indent=2) + "\n")
