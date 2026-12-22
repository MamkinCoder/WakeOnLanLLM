# dovibecodilovka labs

Raspberry Pi gateway for one shared model served by Strata or llama.cpp. People register with one shared passcode. Each gets a personal OpenAI API key shown once. The public page shows a token leaderboard and the PC state. Requests queue at the gateway; at most two reach Strata at once, and AtomicChat has one slot. A request to an off PC sends wake-on-LAN and waits up to eight minutes for Strata.

The gateway keeps only account names, avatar choices, hashed API keys, and usage totals. It does not store prompts or responses. A lost key requires manual account reset from the Pi data file; there is no login or recovery flow.

The public lab panel shows gateway totals and read-only PC statistics. The last completed request rate includes prompt processing and is kept in memory only. The PC stats service reports RAM, GPU utilization and VRAM, CPU load and uptime; it does not report prompts or responses. By default the Pi requests port 8082 on the model host; set `PC_STATS_URL` to override it. Install `scripts/pc-stats.py` as `/opt/qwen4/pc-stats.py` and enable `deploy/qwen4-pc-stats.service` on the PC. Restrict port 8082 to the Pi's IP addresses. The panel shows sensors unavailable if the service or PC is offline.

Muse accepts `medium` directly. Otherwise the gateway maps reasoning effort aliases `minimal` to `low`, `medium` to `high`, and `max` to `xhigh`, both at the top level and in `chat_template_kwargs`.

## AtomicChat on Arch

Install `deploy/run-model.py` at `/opt/qwen4/run-model.py` before updating the systemd unit. The launcher passes other profiles straight to Strata. Install `deploy/atomic.json` at `/home/ya/strata/atomic.json`. The two profiles that accept only one gateway request at a time are Muse and AtomicChat.

The tested directory is `/mnt/models/pyre-test`. Extract [Unsloth b13171 Linux gfx120X](https://github.com/unslothai/llama.cpp/releases/tag/b13171-mix-036ab38) into `latest/`. Place both [AtomicChat AD-IQ2_XS shards](https://huggingface.co/AtomicChat/Qwen4-35B-A3B-Uncensored-GGUF/tree/e2b8f44da7572a0aab765d53989773b6e73eac43), [Unsloth's Q8 DFlash drafter](https://huggingface.co/unsloth/Qwen4-35B-A3B-GGUF/tree/main/MTP) and [PyreEngine's template](https://github.com/H4D3ZS/PyreEngine/blob/main/templates/qwen4-claude-safe.jinja) in the directory. Name the template `template.jinja`. Its tested SHA-256 is `b8c42603ff06e5a62f0e2794a0e4029012d55056da38239591a3bcf588900244`.

This text-only profile locks the 10.7 GiB embedding table in RAM, configures 524,288 tokens with Q4 KV, and lets llama.cpp size the GPU expert cache. The idle controller stops the service after 20 minutes to free both RAM and VRAM. It starts again on demand. A cold HDD load takes several minutes. The 101–117 tokens/s range measures 384-token coding generations with thinking disabled and short prompts. Full-window inference remains untested.

## Strata on Arch

Use [Strata v0.2.38](https://github.com/Niko1221/Strata/releases/tag/v0.2.38) on the RX 9060 XT. Extract the Linux x86_64 Control 0.1.90 archive to `~/strata/control` and the existing `strata-q4-lite-0.1.89-linux-x86_64-hip-rx9070.tar.gz` to `~/strata/engine`. Verify both SHA-256 digests against the release. Check that `~/strata/engine/strata --geometry` reports `q4_lite`. The generic engine reports `flash_next` and cannot read the v6 expert pack. This package includes gfx1200 and its own ROCm libraries. All five profiles prefer the local ROCm 10.2.0 runtime at `/mnt/models/rocm-10.2.0/lib` (HIP 7.17.26434) and retain the engine directory for fallback. Keep the models drive mounted at startup. Verify the loaded libamdhip64 path in `/proc/<engine-pid>/maps` after upgrades.

Download [Unbound v2.0](https://huggingface.co/nokeepai/Qwen4-35B-A3B-Unbound-Strata/tree/89c3b939f620593460cd323ee0dc27c35b1536e0) to `~/strata/unbound`. Keep Ultra, PLE-Q4, Unbound MTP, Vision and the tokenizer directory. Download [Swift Heretic v3](https://huggingface.co/CreeJee/Swift-Qwen4-35B-A3B-Heretic-Multilingual-Fix-Strata/tree/e1752d24c653df464ab00d93592a32b292a0e688) Compact and Balanced to `~/strata/heretic` with their canonical `Qwen4-35B-A3B-MTP.strata`, PLE-Q4, Vision and tokenizer files. Shared files with identical checksums can be symlinked. The generated engine pack references the original model file. Keep both. Copy `deploy/prepare-strata.py` to `~/strata/` and run `cd ~/strata && for tier in Compact Balanced Ultra; do control/python/bin/python3 prepare-strata.py "$tier" || break; done` as the model user.

Build the idle proxy with `GOOS=linux GOARCH=amd64 go build -o strata-idle ./cmd/strata-idle`. Install it as root at `/opt/qwen4/strata-idle` and install the two Strata units from `deploy/` under `/etc/systemd/system/`. Adjust the model user and paths for a different host. On first install run `sudo install -d /var/lib/strata-idle && sudo ln -s /home/ya/strata/compact.json /var/lib/strata-idle/current.json`. Remove any old service override that pins a single pack. Run `sudo systemctl daemon-reload` and `sudo systemctl enable --now strata-idle.service`. The proxy starts Strata on boot and ensures the API is running before forwarding inference requests. Strata unloads the model and vision encoder after 20 minutes without inference (`--idle-unload 1200`). The API stays up with `loaded: false` and reloads the engine on the next generation request. Unloading clears in-memory prompt caches. Restrict its port 8081 to trusted clients. Strata itself listens on loopback port 8083.

The gateway reads filtered counters from `/strata/stats`. Health, model listing and telemetry never start the model or extend its idle timer. Check `/health` on port 8083 for the loaded model and port 8081 for the idle proxy. Compact, Balanced and Ultra request 524,288 tokens (512K) with INT8 KV. NemoChonk is capped at 131,072 tokens (128K). This does not guarantee two full contexts fit simultaneously.

For Muse Glimmer 1.5 30B, unpack the verified `strata-glimmer-0.1.90-linux-x86_64-hip-rx9070.tar.gz` under `~/strata/muse/engine`. Download the [AtomicChat Uncensored pack](https://huggingface.co/AtomicChat/Muse-Glimmer-1.5-30B-Uncensored-GGUF/tree/e7a89419e5ef0e888720dd2eca9c7e76fdbfb9a2) IQ3_S and Q4_0 DFlash files to `/mnt/models/muse-atomic` on the HDD. Place the BF16 projector in `~/strata/muse` on the SSD. The local HIP vision build at `~/strata/muse-fast/release/strata-glimmer` keeps the bundled fallback runtime in `~/strata/muse/engine`. Without that build, the setup script selects the stock CPU image encoder. From `~/strata` run `python /path/to/deploy/prepare-muse.py`. Muse uses a 131,072-token context and one slot for prefix reuse. The Pi queues additional Muse requests. A cold switch allows seven minutes for HDD loading. Keep the shared API alias and start a fresh chat after switching models.

For NemoChonk, place the Heretic Compact pack, DMTP5 and Vision shards, prepared `tokenizer-serve/` and HIP engine under `~/strata/nemochonk-heretic/`. Run `python /path/to/deploy/prepare-nemochonk.py` from `~/strata`. This preset uses 12 CPU threads, 19 GiB of expert RAM, 131,072 tokens of context and GPU image encoding. Start a fresh session when switching families.

Anyone can select a shared pack once per minute via the lab. The Pi persists the choice, waits for running jobs, and applies it through the private idle controller. Changing packs clears the model context cache. Switching never wakes a sleeping machine. The API name stays `qwen4-35b-a3b`.

## Pi setup

Build on the Pi with `go build -o gateway .` or cross-compile on the Mac with `GOOS=linux GOARCH=arm64 go build -o gateway .` and copy the binary. Copy `.env.example` to `/opt/wakeclub/.env` and set a random shared passcode, a different random state secret, and the PC **wired Ethernet** MAC. Keep the environment file mode `0600`. `PC_MAC` can remain blank while the PC is inaccessible: registration works, but requests to an off PC return 503 until wake-on-LAN is configured. The PC BIOS/UEFI and Ethernet adapter must allow wake-on-LAN from shutdown, A Windows startup task can select a one-time Arch boot when the gateway has a fresh wake request, while Windows remains the normal default. Test the complete handoff before relying on overnight use.

Keep `web/page.html` in `/opt/wakeclub/web/page.html`. The gateway reloads a changed template on the next page request and retains the last valid template if an update cannot be read or parsed. Website-only changes to the template or existing assets do not require a gateway restart. Upload files under a temporary name and rename them into place to avoid serving partially transferred files. For example, from the project directory:

```sh
scp web/page.html rpi:/opt/wakeclub/web/page.html.new
ssh rpi 'mv /opt/wakeclub/web/page.html.new /opt/wakeclub/web/page.html'
```

The gateway must be restarted once when first installing this template-loading version. Changes to Go code, routes, or the Content Security Policy still require a backend deployment.

The Pi's Ethernet connects directly to the PC, independently of the Pi's Wi-Fi. Configure the Pi Ethernet as `10.77.0.1/24` with **no gateway or DNS**; its Wi-Fi remains the Internet route. Configure the PC Ethernet as `10.77.0.2/24` with **no gateway or DNS**; the PC keeps Internet through Wi-Fi. Set `WOL_BROADCAST=10.77.0.255:9` and `STRATA_URL=http://10.77.0.2:8081`. Set `PC_MAC` to the PC Ethernet MAC. On Arch, assign the same Ethernet IP and allow the Pi to reach the idle proxy on port 8081.

Create `/opt/wakeclub/data` writable by the service user. Install `deploy/wakeclub@.service` at `/etc/systemd/system/wakeclub@.service`, then enable `wakeclub@YOUR_PI_USER.service`. `LISTEN_ADDR=127.0.0.1:8080` is intended for a local Cloudflare Tunnel. Back up `data/gateway.json`; it contains the only account and leaderboard state.

## Internet access

Once a Cloudflare account and hostname are chosen, create a named Cloudflare Tunnel on the Pi with `cloudflared`. Map its hostname to `http://127.0.0.1:8080` and run `cloudflared` as a systemd service. Keep the gateway's port off the public Internet. Use HTTPS at the public hostname. The `/internal/state` endpoint requires `STATE_SECRET`, but Cloudflare Access must not block `/v1` for coworkers' API clients. A long random registration passcode is essential because the registration form is public.

Install `deploy/nginx-windows.conf` on the Pi and validate nginx before reloading it. On Windows, run `scripts/setup-windows.ps1 -EthernetAlias 'Ethernet' -ArchBootId '{GUID}'` in Administrator PowerShell, using the GUID of the verified one-time Arch firmware entry. It assigns `10.77.0.2/24`, prompts for `STATE_SECRET`, and installs a startup task using the direct Ethernet link. A recent wake request can select the Arch entry for one reboot; without one, Windows sends a `gaming` heartbeat every five seconds. The heartbeat expires after 20 seconds. If the wired connection or agent fails, Windows cannot be distinguished from shutdown. A manual Windows boot that coincides with a pending wake request can be mistaken for the requested wake.

## Visual asset

The scanline overlay adapts [PyBlend's Terminal WiP CodePen](https://codepen.io/PyBlend/pen/zRaqLJ) to the site's blue, orange, and light gray palette. It is CSS only and pauses with the background control or reduced motion preference.

## OpenCode and benchmark

Use the public base URL `https://YOUR_HOST/v1`, model `qwen4-35b-a3b`, and your personal key as the OpenAI API key. `/v1/models` and `/v1/chat/completions` are supported. Strata does not provide legacy text completions. The first request after shutdown can wait up to eight minutes while the PC boots and hands off to Arch; the client must allow that timeout.

After Arch is live, run `API_BASE_URL=https://YOUR_HOST/v1 API_KEY=YOUR_KEY python3 scripts/bench.py`. It runs a single request and a pair of concurrent requests and prints TTFT, output token rates, and aggregate rate.

During a cold start or queue wait, streaming requests receive SSE keepalive comments and non-streaming requests receive JSON whitespace until the model responds. If an error happens after keepalives have started, the HTTP status has already been sent; the response carries an OpenAI-shaped error object instead.

The idle proxy requests Arch shutdown after 40 minutes with no inference requests and no desktop activity. It respects Omarchy's stay-awake setting, interactive SSH sessions and systemd idle/sleep/shutdown inhibitors. If a graphical session exists but its Omarchy idle status is unavailable, shutdown is withheld. Restarting the proxy resets the 40-minute shutdown timer. Strata manages its 20-minute unload timer independently.

The lab opens a read-only, full-window adaptation of [Strata Monitor and Experts](https://github.com/Niko1221/Strata/tree/v0.2.37/terminal/serve/web). The adapted assets and MIT notice are in `assets/strata/`. Only numeric counters, bounded history, fixed status labels and expert ranks cross the gateway. The chart shows saved rankings, updated at one-minute intervals when the engine saves a profile. No admin, chat, request detail or key-management endpoints are forwarded.
