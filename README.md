# dovibecodilovka labs

Raspberry Pi gateway for one shared Radiance model. People register with one shared passcode. Each gets a personal OpenAI API key shown once. The public page shows a token leaderboard and the PC state. Requests queue at the gateway; one request at a time reaches the model. A request to an off PC sends wake-on-LAN and waits up to eight minutes for the PC.

The gateway keeps only account names, avatar choices, hashed API keys, and usage totals. It does not store prompts or responses. A lost key requires manual account reset from the Pi data file; there is no login or recovery flow.

The public lab panel shows gateway totals and read-only PC statistics. The last completed request rate includes prompt processing and is kept in memory only. The PC stats service reports RAM used/available/total, GPU utilization, VRAM, GPU temperature, junction temperature, GPU clock and power, CPU load, CPU temperature and clock, and uptime; it does not report prompts or responses. A sensor that cannot be read is omitted, and the panel shows a dash instead of a fake zero. By default the Pi requests port 8082 on the model host; set `PC_STATS_URL` to override it. Install `scripts/pc-stats.py` as `/opt/qwen4/pc-stats.py` and enable `deploy/qwen4-pc-stats.service` on the PC. Restrict port 8082 to the Pi's IP addresses.

The gateway maps reasoning effort aliases `minimal` to `low`, `medium` to `high`, and `max` to `xhigh`, both at the top level and in `chat_template_kwargs`.

## Radiance on Arch

The whole Lab runs on [Radiance](https://github.com/anthrris72/radiance) (built from source for gfx1201 against the local ROCm 10.2.0 runtime at `/mnt/models/rocm-10.2.0`) on the RX 9060 XT. Radiance listens on loopback port 8084 with one inference slot (`max-num-seqs: 1`) and a 262,144-token context. It needs `LimitMEMLOCK=infinity` and `RADIANCE_HOME` pointing at its build's `radiance_home`; see `deploy/radiance.service`.

Two models share the engine, both Qwen4 35B A3B with DFlash2, adaptive speculation, prefix caching, native vision/video/PDF and tool calling:

- **fast** — `davetha/Qwen4-35B-A3B-Uncensored-Radiance-IQ3R-V4-DFlash2` (36.1 GiB), config `radiance-fast.yaml`.
- **quality** — `willc0de4food/Swift-Qwen4-35B-A3B-Uncensored-Heretic-Radiance-IQ4R-V4-DFlash2` (39.4 GiB), config `radiance-quality.yaml`. Its memory allocation is validated on first load, not assumed identical to fast.

`/home/ya/radiance/radiance.yaml` is a symlink to the active model's config. The lifecycle proxy swaps it and restarts `radiance.service`, so switching unloads the previous model before loading the next one; both are never resident at once. The marker file `/var/lib/radiance-idle/model` records the active model (`fast` or `quality`) and survives reboots.

Build the lifecycle proxy with `GOOS=linux GOARCH=amd64 go build -o radiance-idle ./cmd/radiance-idle`. Install it as root at `/opt/qwen4/radiance-idle` and install `deploy/radiance-idle.service` under `/etc/systemd/system/`. On first install run `sudo install -d /var/lib/radiance-idle && echo fast | sudo tee /var/lib/radiance-idle/model`. Run `sudo systemctl daemon-reload` and `sudo systemctl enable --now radiance-idle.service`. The proxy starts Radiance on boot, ensures the API is healthy before forwarding inference requests, serves `/stats` and `/models` for the dashboard, and accepts model selection on `POST /mode` (header `X-Lab-Mode`) and restarts on `POST /restart` from the Pi. Restrict its port 8081 to trusted clients. The Pi never talks to Radiance directly.

The gateway reads filtered counters from the proxy's `/stats` and model availability from `/models`. Health, model listing and telemetry never start the model or extend its idle timer. The API name stays `qwen4-35b-a3b` for both models; context profiles are capped at 256K so clients cannot exceed the loaded model's window.

Anyone can select a shared model once per minute via the lab. The Pi persists the choice, waits for running jobs, and applies it through the private lifecycle proxy. Switching clears the prompt cache and never wakes a sleeping machine. The quality model's lab card stays disabled until its download finishes.

## Pi setup

Build on the Pi with `go build -o gateway .` or cross-compile on the Mac with `GOOS=linux GOARCH=arm64 go build -o gateway .` and copy the binary. Copy `.env.example` to `/opt/wakeclub/.env` and set a random shared passcode, a different random state secret, and the PC **wired Ethernet** MAC. Keep the environment file mode `0600`. `PC_MAC` can remain blank while the PC is inaccessible: registration works, but requests to an off PC return 503 until wake-on-LAN is configured. The PC BIOS/UEFI and Ethernet adapter must allow wake-on-LAN from shutdown, A Windows startup task can select a one-time Arch boot when the gateway has a fresh wake request, while Windows remains the normal default. Test the complete handoff before relying on overnight use.

Keep `web/page.html` in `/opt/wakeclub/web/page.html`. The gateway reloads a changed template on the next page request and retains the last valid template if an update cannot be read or parsed. Website-only changes to the template or existing assets do not require a gateway restart. Upload files under a temporary name and rename them into place to avoid serving partially transferred files. For example, from the project directory:

```sh
scp web/page.html rpi:/opt/wakeclub/web/page.html.new
ssh rpi 'mv /opt/wakeclub/web/page.html.new /opt/wakeclub/web/page.html'
```

The gateway must be restarted once when first installing this template-loading version. Changes to Go code, routes, or the Content Security Policy still require a backend deployment.

The Pi's Ethernet connects directly to the PC, independently of the Pi's Wi-Fi. Configure the Pi Ethernet as `10.77.0.1/24` with **no gateway or DNS**; its Wi-Fi remains the Internet route. Configure the PC Ethernet as `10.77.0.2/24` with **no gateway or DNS**; the PC keeps Internet through Wi-Fi. Set `WOL_BROADCAST=10.77.0.255:9` and `RADIANCE_URL=http://10.77.0.2:8081`. Set `PC_MAC` to the PC Ethernet MAC. On Arch, assign the same Ethernet IP and allow the Pi to reach the lifecycle proxy on port 8081.

Create `/opt/wakeclub/data` writable by the service user. Install `deploy/wakeclub@.service` at `/etc/systemd/system/wakeclub@.service`, then enable `wakeclub@YOUR_PI_USER.service`. `LISTEN_ADDR=127.0.0.1:8080` is intended for a local Cloudflare Tunnel. Back up `data/gateway.json`; it contains the only account and leaderboard state.

## Internet access

Once a Cloudflare account and hostname are chosen, create a named Cloudflare Tunnel on the Pi with `cloudflared`. Map its hostname to `http://127.0.0.1:8080` and run `cloudflared` as a systemd service. Keep the gateway's port off the public Internet. Use HTTPS at the public hostname. The `/internal/state` endpoint requires `STATE_SECRET`, but Cloudflare Access must not block `/v1` for coworkers' API clients. A long random registration passcode is essential because the registration form is public.

Install `deploy/nginx-windows.conf` on the Pi and validate nginx before reloading it. On Windows, run `scripts/setup-windows.ps1 -EthernetAlias 'Ethernet' -ArchBootId '{GUID}'` in Administrator PowerShell, using the GUID of the verified one-time Arch firmware entry. It assigns `10.77.0.2/24`, prompts for `STATE_SECRET`, and installs a startup task using the direct Ethernet link. A recent wake request can select the Arch entry for one reboot; without one, Windows sends a `gaming` heartbeat every five seconds. The heartbeat expires after 20 seconds. If the wired connection or agent fails, Windows cannot be distinguished from shutdown. A manual Windows boot that coincides with a pending wake request can be mistaken for the requested wake.

## Visual asset

The scanline overlay adapts [PyBlend's Terminal WiP CodePen](https://codepen.io/PyBlend/pen/zRaqLJ) to the site's blue, orange, and light gray palette. It is CSS only and pauses with the background control or reduced motion preference.

## OpenCode and benchmark

Use the public base URL `https://YOUR_HOST/v1`, model `qwen4-35b-a3b`, and your personal key as the OpenAI API key. `/v1/models` and `/v1/chat/completions` are supported. Radiance does not provide legacy text completions. The first request after shutdown can wait up to eight minutes while the PC boots and hands off to Arch; the client must allow that timeout.

After Arch is live, run `API_BASE_URL=https://YOUR_HOST/v1 API_KEY=YOUR_KEY python3 scripts/bench.py`. It runs a single request and a pair of concurrent requests and prints TTFT, output token rates, and aggregate rate.

During a cold start or queue wait, streaming requests receive SSE keepalive comments and non-streaming requests receive JSON whitespace until the model responds. If an error happens after keepalives have started, the HTTP status has already been sent; the response carries an OpenAI-shaped error object instead.

The lifecycle proxy requests Arch shutdown after 40 minutes with no inference requests and no desktop activity. It respects Omarchy's stay-awake setting, interactive SSH sessions and systemd idle/sleep/shutdown inhibitors. If a graphical session exists but its Omarchy idle status is unavailable, shutdown is withheld. Restarting the proxy resets the 40-minute shutdown timer.