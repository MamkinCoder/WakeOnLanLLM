import json
from pathlib import Path

root = Path.cwd()
folder = root / "nemochonk-heretic"
engine = folder / "engine" / "strata-nemochonk"
model = folder / "Concise-NemoChonk-Nano-95B-A7B-Heretic-Uncensored-Compact.strata"
draft = folder / "NemoChonk-Nano-95B-A7B-DMTP5.strata"
vision = folder / "NemoChonk-Nano-95B-A7B-Vision.strata"
tokenizer = folder / "tokenizer-serve"
for path in [engine, model, draft, vision, tokenizer / "vocab.json", root / "control/serve/server.py"]:
    if not path.is_file():
        raise SystemExit(f"Missing {path}")
config = {
    "exe": str(engine),
    "args": ["--model", str(model), "--ctx", "131072"],
    "user_args": ["--ram-gib", "19", "--dmtp5", str(draft), "--cpu-experts", "12", "--spec", "1"],
    "env": {"NCX_DRAFT": "1", "NCX_SPEC_CPU": "1", "NCX_SPEC_MTP": "1", "NCX_PAGEABLE_RAM_GIB": "0"},
    "cwd": str(root / "control"),
    "tokenizer": str(tokenizer),
    "model_name": "qwen4-35b-a3b",
    "arch": "nemochonk",
    "family": "nemochonk",
    "log": str(folder / "run.log"),
    "lib_dirs": ["/mnt/models/rocm-10.2.0/lib", str(engine.parent)],
    "port": 8083,
    "host": "127.0.0.1",
    "backend": "hip",
    "nemochonk_vision": str(vision),
    "nemochonk_vision_device": "gpu",
    "nemochonk_dmtp5": str(draft),
    "reasoning_effort": "none",
    "sampling": {"temperature": 1.0, "top_p": 1.0, "min_p": 0.005},
}
(root / "nemochonk.json").write_text(json.dumps(config, indent=2) + "\n")
