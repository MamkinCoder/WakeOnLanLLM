import concurrent.futures
import json
import os
import time
import urllib.request


base = os.environ["API_BASE_URL"].rstrip("/")
key = os.environ["API_KEY"]
model = os.environ.get("MODEL", "qwen4-35b-a3b")
prompt = os.environ.get("BENCH_PROMPT", "Explain how a hash table handles collisions, then give a short Python example.")


def run_one(index):
    payload = json.dumps({"model": model, "messages": [{"role": "user", "content": prompt}], "max_tokens": 256, "stream": True}).encode()
    req = urllib.request.Request(base + "/chat/completions", payload, {"Authorization": "Bearer " + key, "Content-Type": "application/json"})
    start = time.monotonic()
    first = None
    usage = None
    with urllib.request.urlopen(req, timeout=360) as response:
        for line in response:
            if not line.startswith(b"data: ") or line.strip() == b"data: [DONE]":
                continue
            data = json.loads(line[6:])
            if first is None and data.get("choices", [{}])[0].get("delta", {}).get("content"):
                first = time.monotonic()
            if data.get("usage"):
                usage = data["usage"]
    end = time.monotonic()
    if not usage:
        raise RuntimeError("SmallTide returned no token usage")
    return {"client": index, "seconds": round(end - start, 2), "ttft_seconds": round(first - start, 2) if first else None, "prompt_tokens": usage["prompt_tokens"], "output_tokens": usage["completion_tokens"], "output_tokens_per_second": round(usage["completion_tokens"] / (end - (first or start)), 2)}


for clients in (1, 2):
    started = time.monotonic()
    with concurrent.futures.ThreadPoolExecutor(max_workers=clients) as pool:
        results = list(pool.map(run_one, range(1, clients + 1)))
    elapsed = time.monotonic() - started
    print(json.dumps({"clients": clients, "elapsed_seconds": round(elapsed, 2), "aggregate_output_tokens_per_second": round(sum(r["output_tokens"] for r in results) / elapsed, 2), "results": results}, indent=2))
