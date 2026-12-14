# dovibecodilovka labs

Raspberry Pi gateway for one shared SmallTide Qwen4 model. People register with one shared passcode. Each gets a personal OpenAI API key shown once. The public page shows a token leaderboard and the PC state. Requests queue at the gateway; at most two reach SmallTide at once. A request to an off PC sends wake-on-LAN and waits up to four minutes for SmallTide.

The gateway keeps only account names, avatar choices, hashed API keys, and usage totals. It does not store prompts or responses. A lost key requires manual account reset from the Pi data file; there is no login or recovery flow.

The public lab panel shows gateway totals and read-only PC statistics. The last completed request rate includes prompt processing and is kept in memory only. The PC stats service reports RAM, GPU utilization and VRAM, CPU load and uptime; it does not report prompts or responses. By default the Pi requests port 8082 on the model host; set `PC_STATS_URL` to override it. Install `scripts/pc-stats.py` as `/opt/qwen4/pc-stats.py` and enable `deploy/qwen4-pc-stats.service` on the PC. Restrict port 8082 to the Pi's IP addresses. The panel shows sensors unavailable if the service or PC is offline.

For chat requests, the gateway maps reasoning effort aliases `minimal` to `low`, `medium` to `high`, and `max` to `xhigh`, both at the top level and in `chat_template_kwargs`.

## Planned Qwen4 sampling defaults

When the gateway is connected to llama.cpp, choose defaults for each chat completion from the requested thinking mode. For thinking enabled, use temperature `1.0`, top-p `0.95`, top-k `20`, min-p `0.0`, and presence penalty `0.0`. For thinking disabled, use temperature `0.7`, top-p `0.8`, top-k `20`, min-p `0.0`, and presence penalty `1.5`, following [Qwen's recommendations](https://huggingface.co/Qwen/Qwen4-35B-A3B). Preserve sampling parameters explicitly supplied by the client and do not change reasoning settings or budgets. Detect the supported OpenAI-style effort and Qwen template controls, default to the model's thinking mode if none are supplied, and test streaming and non-streaming requests against the actual backend before deploying.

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

Build on the Pi with `go build -o gateway .` or cross-compile on the Mac with `GOOS=linux GOARCH=arm64 go build -o gateway .` and copy the binary. Copy `.env.example` to `/opt/wakeclub/.env` and set a random shared passcode, a different random state secret, and the PC **wired Ethernet** MAC. Keep the environment file mode `0600`. `PC_MAC` can remain blank while the PC is inaccessible: registration works, but requests to an off PC return 503 until wake-on-LAN is configured. The PC BIOS/UEFI and Ethernet adapter must allow wake-on-LAN from shutdown, A Windows startup task can select a one-time Arch boot when the gateway has a fresh wake request, while Windows remains the normal default. Test the complete handoff before relying on overnight use.

The Pi's Ethernet connects directly to the PC, independently of the Pi's Wi-Fi. Configure the Pi Ethernet as `10.77.0.1/24` with **no gateway or DNS**; its Wi-Fi remains the Internet route. Configure the PC Ethernet as `10.77.0.2/24` with **no gateway or DNS**; the PC keeps Internet through Wi-Fi. Set `WOL_BROADCAST=10.77.0.255:9` and `SMALLTIDE_URL=http://10.77.0.2:8081`. Set `PC_MAC` to the PC Ethernet MAC. On Arch, assign the same Ethernet IP and allow the Pi to reach the idle proxy on port 8081.

Create `/opt/wakeclub/data` writable by the service user. Install `deploy/wakeclub@.service` at `/etc/systemd/system/wakeclub@.service`, then enable `wakeclub@YOUR_PI_USER.service`. `LISTEN_ADDR=127.0.0.1:8080` is intended for a local Cloudflare Tunnel. Back up `data/gateway.json`; it contains the only account and leaderboard state.

## Internet access

Once a Cloudflare account and hostname are chosen, create a named Cloudflare Tunnel on the Pi with `cloudflared`. Map its hostname to `http://127.0.0.1:8080` and run `cloudflared` as a systemd service. Keep the gateway's port off the public Internet. Use HTTPS at the public hostname. The `/internal/state` endpoint requires `STATE_SECRET`, but Cloudflare Access must not block `/v1` for coworkers' API clients. A long random registration passcode is essential because the registration form is public.

Install `deploy/nginx-windows.conf` on the Pi and validate nginx before reloading it. On Windows, run `scripts/setup-windows.ps1 -EthernetAlias 'Ethernet' -ArchBootId '{GUID}'` in Administrator PowerShell, using the GUID of the verified one-time Arch firmware entry. It assigns `10.77.0.2/24`, prompts for `STATE_SECRET`, and installs a startup task using the direct Ethernet link. A recent wake request can select the Arch entry for one reboot; without one, Windows sends a `gaming` heartbeat every five seconds. The heartbeat expires after 20 seconds. If the wired connection or agent fails, Windows cannot be distinguished from shutdown. A manual Windows boot that coincides with a pending wake request can be mistaken for the requested wake.

## Visual asset

The scanline overlay adapts [PyBlend's Terminal WiP CodePen](https://codepen.io/PyBlend/pen/zRaqLJ) to the site's blue, orange, and light gray palette. It is CSS only and pauses with the background control or reduced motion preference.

## OpenCode and benchmark

Use the public base URL `https://YOUR_HOST/v1`, model `qwen4-35b-a3b`, and your personal key as the OpenAI API key. `/v1/models`, `/v1/chat/completions`, and `/v1/completions` are supported. The first request after shutdown can wait up to eight minutes while the PC boots and hands off to Arch; the client must allow that timeout.

After Arch is live, run `API_BASE_URL=https://YOUR_HOST/v1 API_KEY=YOUR_KEY python3 scripts/bench.py`. It runs a single request and a pair of concurrent requests and prints TTFT, output token rates, and aggregate rate. Use SmallTide's own `./smalltide.sh bench --workload prose --runs 3` for engine-level measurements. Real RX 9060 XT Qwen4 results are pending access to the Arch PC.

The SmallTide idle proxy listens on port 8081 and forwards to SmallTide on loopback port 8083. It stops `smalltide-qwen4.service` after 20 minutes without requests and starts it again on demand. Health checks and model listing do not wake the model; unloading clears the in-memory prefix cache. Install `deploy/smalltide-idle.service` and `deploy/smalltide-qwen4.service` on the model host, with `/opt/qwen4/qwen4-current.env` binding `127.0.0.1:8083`, the executable at `/opt/qwen4/smalltide-cli-current`, and the required ROCm runtime libraries in `/opt/qwen4/rocm-runtime`. The first inference after unloading waits for the model to load.

The deployed model files, executable and ROCm runtime are on the Arch SSD. The full ROCm SDK is also available at `/opt/qwen4/rocm-sdk`; use `HIP_PATH=/opt/qwen4/rocm-sdk ROCM_PATH=/opt/qwen4/rocm-sdk SMALLTIDE_HIPCC=/opt/qwen4/rocm-sdk/bin/hipcc SMALLTIDE_HIP_ARCH=gfx1200 cargo build --release -p smalltide-cli` when rebuilding on this machine. SmallTide's upstream `SMALLTIDE_REASONING_BUDGET=8192` replaces the former local thinking-cap patch. The maintained checkout retains the image-format patch for WebP, GIF and BMP.

During a cold start or queue wait, streaming requests receive SSE keepalive comments and non-streaming requests receive JSON whitespace until the model responds. If an error happens after keepalives have started, the HTTP status has already been sent; the response carries an OpenAI-shaped error object instead.

The idle proxy requests Arch shutdown after 40 minutes with no inference requests and no desktop activity. It respects Omarchy's stay-awake setting, interactive SSH sessions and systemd idle/sleep/shutdown inhibitors. If a graphical session exists but its Omarchy idle status is unavailable, shutdown is withheld. The 20-minute model-unload timer is independent of the 40-minute shutdown timer; restarting the proxy resets both.
