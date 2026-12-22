import json
import sys
import subprocess
from pathlib import Path

root = Path.cwd()
sys.path.insert(0, str(root / "control"))
import setup
from strata_control import qwen4_family as qwen

engine = root / "engine"
build = sys.argv[1].capitalize() if len(sys.argv) > 1 else "Compact"
if build not in ("Compact", "Balanced", "Ultra"):
    sys.exit("Choose Compact, Balanced or Ultra")
if build == "Ultra":
    folder = root / "unbound"
    model = folder / "Qwen4-35B-A3B-Unbound-Ultra.strata"
    mtp = folder / "Qwen4-35B-A3B-Unbound-MTP.strata"
else:
    folder = root / "heretic"
    model = folder / f"Swift-Qwen4-35B-A3B-Heretic-{build}-v3-Multilingual-Fix.strata"
    mtp = folder / "Qwen4-35B-A3B-MTP.strata"
table = folder / "Qwen4-35B-A3B-PLE-Q4.gguf"
vision = folder / "Qwen4-35B-A3B-Vision.strata"
cpu_reader = engine / "strata-vision"
gpu_reader = engine / "strata-vision-hip"
gpu_vision = build != "Ultra"
tokenizer = {name: folder / "tokenizer" / name for name in qwen.HF_DIR_LAYOUT}
for path in [model, table, mtp, vision, *tokenizer.values(), engine / "strata", cpu_reader]:
    if not path.is_file():
        sys.exit(f"Missing {path}")
if gpu_vision and not gpu_reader.is_file():
    sys.exit(f"Missing {gpu_reader}")
geometry = subprocess.check_output([engine / "strata", "--geometry"], text=True).strip()
if geometry != "q4_lite":
    sys.exit(f"Expected q4_lite, got {geometry}")
paths = qwen.main_paths(folder, build)
prepared = setup.qwen4_main_prepare(paths, model, table, tokenizer, mtp, vision, build=build)
if not all(prepared[key] for key in ("ok", "vision_ok", "mtp_ok")):
    sys.exit(str(prepared))
config = {
    "exe": str(engine / "strata"),
    "args": qwen.main_engine_args(paths, table, ctx=524288, kv="int8", vision=True, build=build, backend="hip"),
    "cwd": str(root / "control"),
    "tokenizer": str(paths["pack"] / "tokenizer"),
    "model_name": "qwen4-35b-a3b",
    "arch": setup.QWEN4_FAMILIES[qwen.FAMILY]["arch"],
    "lib_dirs": ["/mnt/models/rocm-10.2.0/lib", str(engine)],
    "log": str(root / "engine.log"),
    "expert_profile_save": str(folder / f"{build.lower()}.bin"),
    "expert_profile_save_every": 1,
    "port": 8083,
    "host": "127.0.0.1",
    "backend": "hip",
    "drafting": "off",
    "env": dict(qwen.MAIN_ENV),
    **qwen.effort_keys("low"),
    qwen.MTP_CONFIG_KEY: str(paths["mtp_rt"]),
    qwen.MTP_MODE_KEY: "on",
    qwen.MTP_SPEC_CONFIG_KEY: 3 if build == "Ultra" else 4,
    "vision": qwen.main_vision_section(gpu_reader if gpu_vision else cpu_reader, paths, 1024, gpu=gpu_vision, cpu_exe=cpu_reader),
}
config["args"] += ["--pcie-frac", "0.50"]
if build == "Balanced":
    config["args"] += ["--kv-resident", "20480"]
    config["user_args"] = ["--pool-workers", "7", "--pool-cores", "1,2,3,4,5,6,7"]
    config["args"] += config["user_args"]
    config["env"]["STRATA_KV_HOST_LAZY"] = "1"
if build != "Ultra":
    config["qwen4_draft_vocab"] = "cyrillic"
(root / f"{build.lower()}.json").write_text(json.dumps(config, indent=2) + "\n")
