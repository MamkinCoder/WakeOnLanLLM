import json
import sys
import subprocess
from pathlib import Path

root = Path.cwd()
sys.path.insert(0, str(root / "control"))
import setup
from strata_control import qwen4_family as qwen

folder = root / "unbound"
engine = root / "engine"
model = folder / "Qwen4-35B-A3B-Unbound-Ultra.strata"
table = folder / "Qwen4-35B-A3B-PLE-Q4.gguf"
mtp = folder / "Qwen4-35B-A3B-Unbound-MTP.strata"
vision = folder / "Qwen4-35B-A3B-Vision.strata"
tokenizer = {name: folder / "tokenizer" / name for name in qwen.HF_DIR_LAYOUT}
for path in [model, table, mtp, vision, *tokenizer.values(), engine / "strata", engine / "strata-vision"]:
    if not path.is_file():
        sys.exit(f"Missing {path}")
geometry = subprocess.check_output([engine / "strata", "--geometry"], text=True).strip()
if geometry != "q4_lite":
    sys.exit(f"Expected q4_lite, got {geometry}")
paths = qwen.main_paths(folder, "Ultra")
prepared = setup.qwen4_main_prepare(paths, model, table, tokenizer, mtp, vision, build="Ultra")
if not all(prepared[key] for key in ("ok", "vision_ok", "mtp_ok")):
    sys.exit(str(prepared))
config = {
    "exe": str(engine / "strata"),
    "args": qwen.main_engine_args(paths, table, ctx=262144, kv="int8", vision=True, build="Ultra", backend="hip"),
    "cwd": str(root / "control"),
    "tokenizer": str(paths["pack"] / "tokenizer"),
    "model_name": "qwen4-35b-a3b",
    "arch": setup.QWEN4_FAMILIES[qwen.FAMILY]["arch"],
    "lib_dirs": [str(engine)],
    "log": str(root / "engine.log"),
    "expert_profile_save": str(root / "learned.bin"),
    "expert_profile_save_every": 1,
    "port": 8083,
    "host": "127.0.0.1",
    "backend": "hip",
    "drafting": "off",
    "env": dict(qwen.MAIN_ENV),
    **qwen.effort_keys("low"),
    qwen.MTP_CONFIG_KEY: str(paths["mtp_rt"]),
    qwen.MTP_MODE_KEY: "on",
    qwen.MTP_SPEC_CONFIG_KEY: 2,
    "vision": qwen.main_vision_section(engine / "strata-vision", paths, 1024, gpu=False),
}
(root / "ultra.json").write_text(json.dumps(config, indent=2) + "\n")
