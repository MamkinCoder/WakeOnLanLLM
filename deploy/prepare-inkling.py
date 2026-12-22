import json
from pathlib import Path

root = Path.cwd()
folder = root / "inkling-sc117"
engine, = folder.glob("components/shapes/inkling2/engine/*-linux-x86_64-hip-*/strata-inkling")
model = folder / "Inkling-2-Mini-SQ-15-abliterated.strata"
vision = folder / "Inkling-2-Mini-Vision.strata"
tokenizer = folder / "strata-tokenizer"
for path in [engine, model, vision, folder / "dflash2.safetensors", tokenizer / "tokenizer.json", tokenizer / "chat_template.jinja"]:
    if not path.is_file():
        raise SystemExit(f"Missing {path}")
config = {
    "exe": str(engine),
    "args": ["--native", str(model), "--max-context", "262144", "--kv", "fp8",
             "--vision", str(vision), "--vision-reader", "cpu",
             "--draft", "on", "--draft-beam", "1", "--draft-adapt"],
    "cwd": str(root / "control"),
    "tokenizer": str(tokenizer),
    "model_name": "qwen4-35b-a3b",
    "arch": "inkling2_loop",
    "log": str(folder / "run.log"),
    "lib_dirs": [str(engine.parent)],
    "port": 8083,
    "host": "127.0.0.1",
    "drafting": "dflash2",
    "backend": "hip",
    "conversation_cache_gb": 0,
}
(root / "inkling.json").write_text(json.dumps(config, indent=2) + "\n")
