# dovibecodilovka labs

Raspberry Pi gateway for one shared SmallTide Qwen4 model. People register with one shared passcode. Each gets a personal OpenAI API key shown once. The public page shows a token leaderboard and the PC state. Requests queue at the gateway; at most two reach SmallTide at once. A request to an off PC sends wake-on-LAN and waits up to four minutes for SmallTide.

The gateway keeps only account names, avatar choices, hashed API keys, and usage totals. It does not store prompts or responses. A lost key requires manual account reset from the Pi data file; there is no login or recovery flow.

## Verified SmallTide settings

As of 2026-12-07, [SmallTide's Qwen4 README](https://github.com/raspy135/SmallTide#readme) lists native Linux HIP support for `gfx1200` / RX 9060 XT 16 GB and an OpenAI API at `/v1`. Its [headless Qwen4 profile](https://github.com/raspy135/SmallTide/blob/main/.env.qwen4.headless.example) sets `SMALLTIDE_LANES=2`, `SMALLTIDE_MAX_SEQ=262144`, `SMALLTIDE_PREFIX_CACHE=1`, `SMALLTIDE_DRAFTER=dflash2`, `SMALLTIDE_EXPERT_RAM_MB=6144`, and `SMALLTIDE_PLE_RAM_MB=64`. The [monitor profile](https://github.com/raspy135/SmallTide/blob/main/.env.qwen4.monitor.example) defaults to one lane, so set it to two for this gateway. [The Qwen4 server code](https://github.com/raspy135/SmallTide/blob/main/crates/smalltide-cli/src/qwen4_server.rs) queues pending jobs and reports prompt, completion, and cached tokens even in streaming replies. The PLE/Engram table is read from NVMe with a RAM hot-row cache; the gateway does not manage KV snapshots.

On the Arch PC, use SmallTide's Qwen4 installer when available. The Ryzen 5600 has no integrated graphics, so start with SmallTide's **monitor** profile while the display is connected to the RX 9060 XT. Verify or set:

```dotenv
SMALLTIDE_ENGINE=qwen4
SMALLTIDE_BACKEND=hip
SMALLTIDE_HOST=0.0.0.0
SMALLTIDE_LANES=2
SMALLTIDE_MAX_SEQ=262144
SMALLTIDE_PREFIX_CACHE=1
SMALLTIDE_SPEC=1
SMALLTIDE_DRAFTER=dflash2
```

The 256K setting is a target, not a measured guarantee on this PC. Use the generated expert RAM and PLE settings, then measure actual resident VRAM, RAM, context behavior, and single/dual request speeds. Do not start a second SmallTide instance. Allow LAN access to port 8000 from the Pi only; the public tunnel points only to this gateway.

## Pi setup

Build on the Pi with `go build -o gateway .` or cross-compile on the Mac with `GOOS=linux GOARCH=arm64 go build -o gateway .` and copy the binary. Copy `.env.example` to `/opt/wakeclub/.env` and set a random shared passcode, a different random state secret, the PC **wired Ethernet** MAC, its Arch LAN address, and the LAN broadcast address. Keep the environment file mode `0600`. `PC_MAC` can remain blank while the PC is inaccessible: registration works, but requests to an off PC return 503 until wake-on-LAN is configured. The PC BIOS/UEFI and Ethernet adapter must allow wake-on-LAN from shutdown, and Arch must be the default boot entry for unattended wake. Test a real cold wake before relying on overnight use.

Create `/opt/wakeclub/data` writable by the service user. Install `deploy/wakeclub@.service` at `/etc/systemd/system/wakeclub@.service`, then enable `wakeclub@YOUR_PI_USER.service`. `LISTEN_ADDR=127.0.0.1:8080` is intended for a local Cloudflare Tunnel. Back up `data/gateway.json`; it contains the only account and leaderboard state.

## Internet access

Once a Cloudflare account and hostname are chosen, create a named Cloudflare Tunnel on the Pi with `cloudflared`. Map its hostname to `http://127.0.0.1:8080` and run `cloudflared` as a systemd service. Keep the gateway's port off the public Internet. Use HTTPS at the public hostname. The `/internal/state` endpoint requires `STATE_SECRET`, but Cloudflare Access must not block `/v1` for coworkers' API clients. A long random registration passcode is essential because the registration form is public.

On Windows, run `scripts/windows-gaming.ps1` at sign-in with Task Scheduler, passing the public HTTPS gateway URL and `STATE_SECRET`. It sends a `gaming` heartbeat every 30 seconds; the state expires after 90 seconds. When Arch and SmallTide answer `/health`, the page shows `ready`; otherwise it shows `off`. With no Windows heartbeat, the gateway cannot distinguish Windows gaming from a powered-off PC.

## Visual asset

The scanline tile is [Simple Horizontal Light](https://www.transparenttextures.com/simple-horizontal-light.html) by Fabricio via Subtle Patterns, used under [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0/). The original 4×4 PNG is stored locally in assets/scanlines.png.

## OpenCode and benchmark

Use the public base URL `https://YOUR_HOST/v1`, model `qwen4-35b-a3b`, and your personal key as the OpenAI API key. `/v1/models`, `/v1/chat/completions`, and `/v1/completions` are supported. The first request after shutdown can wait up to four minutes while the PC boots; the client must allow that timeout.

After Arch is live, run `API_BASE_URL=https://YOUR_HOST/v1 API_KEY=YOUR_KEY python3 scripts/bench.py`. It runs a single request and a pair of concurrent requests and prints TTFT, output token rates, and aggregate rate. Use SmallTide's own `./smalltide.sh bench --workload prose --runs 3` for engine-level measurements. Real RX 9060 XT Qwen4 results are pending access to the Arch PC.
