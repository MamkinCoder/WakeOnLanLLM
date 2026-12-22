"use strict";

const $ = (id) => document.getElementById(id);
const SPRITE = "sprite.svg";
const icon = (name, cls = "st-icon") => `<svg class="${cls}" aria-hidden="true"><use href="${SPRITE}#i-${name}"/></svg>`;
const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[c]));
const fmt = (n, d = 0) => (n == null || Number.isNaN(n) ? "–" : Number(n).toLocaleString(undefined, {maximumFractionDigits: d, minimumFractionDigits: d}));
const kfmt = (n) => (n == null ? "–" : n >= 1000 ? `${fmt(n / 1000, n >= 10000 ? 0 : 1)}k` : fmt(n));
const ctxfmt = (n) => (n && n % 1024 === 0 ? `${fmt(n / 1024)}K` : kfmt(n));
const gb = (b, d = 1) => (b == null ? "–" : fmt(b / 1073741824, d));
function expertsInVramPct(eng, hw) {
  if (eng.expert_slots > 0 && eng.experts > 0) return Math.min(100, (100 * eng.expert_slots) / eng.experts);
  const cacheBytes = (eng.expert_cache_mib || 0) * 1048576;
  return hw.gpu_mem_total ? Math.min(100, (100 * cacheBytes) / hw.gpu_mem_total) : 0;
}
const busy=null, modelOp=null, reqShowAll=false;
const METRICS = [
  {key: "model", label: "Model", icon: "info", unit: ""},
  {key: "speed", label: "Speed", icon: "gauge", unit: "t/s", series: "tok_s"},
  {key: "gpu", label: "GPU load", icon: "gpu", unit: "%", series: "gpu_util", max: 100,
   hint: "Share of the time the GPU had work to do. It does not say how much of its compute is in use."},
  {key: "vram", label: "VRAM", icon: "layers", unit: "GB", series: "gpu_mem_used"},
  {key: "temp", label: "GPU temp", icon: "thermometer", unit: "°C", series: "gpu_temp", tone: "warn"},
  {key: "power", label: "Power", icon: "bolt", unit: "W", series: "gpu_power"},
  {key: "pcie", label: "PCIe", icon: "link", unit: "", series: "gpu_pcie_rx_mb", tone: "info"},
  {key: "cpu", label: "CPU", icon: "cpu", unit: "%", series: "cpu", max: 100},
  {key: "disk", label: "Disk read", icon: "disk", unit: "MB/s", series: "disk_read_mb", tone: "info"},
];
$("metrics").innerHTML = METRICS.map((m) => `
  <div class="st-card metric-card${m.key === "model" ? " model-card" : ""}"><div class="st-metric">
    <span class="st-metric__label" id="ml-${m.key}"${m.hint ? ` title="${esc(m.hint)}"` : ""}>${icon(m.icon, "st-icon st-icon--sm")}${esc(m.label)}</span>
    ${m.key === "speed" ? `<div class="speed-values">
      <div><span class="st-metric__value" id="mv-speed">-</span><span class="st-metric__sub" id="ms-speed">Decode</span><span class="st-metric__sub speed-range" id="sr-speed"></span></div>
      <div class="speed-prefill"><span class="st-metric__value" id="mv-prefill">-</span><span class="st-metric__sub" id="ms-prefill">Prefill</span><span class="st-metric__sub speed-range" id="sr-prefill"></span></div>
    </div>` : m.key === "model" ? `<span class="st-metric__value model-card__name" id="mv-model">–</span>
    <span class="st-metric__sub" id="ms-model"></span>` : `<span class="st-metric__value" id="mv-${m.key}">–</span>
    <span class="st-metric__sub" id="ms-${m.key}"></span>${m.key === "temp" || m.key === "power" ? `<span class="st-metric__sub speed-range" id="sr-${m.key}"></span>` : ""}`}
    ${m.key === "model" ? `<div class="model-card__facts" id="model-facts"></div>` : `<svg class="st-metric__spark" id="sp-${m.key}" viewBox="0 0 100 32" preserveAspectRatio="none"${m.tone ? ` data-tone="${m.tone}"` : ""}>
      <path class="area" fill="currentColor" opacity=".12"/><path class="line" fill="none" stroke="currentColor"
      stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round" vector-effect="non-scaling-stroke"/>
      ${m.key === "speed" ? `<g id="sp-prefill" class="speed-prefill"><path class="area" fill="currentColor" opacity=".12"/>
      <path class="line" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"
      stroke-linecap="round" vector-effect="non-scaling-stroke"/></g>` : ""}</svg>`}</div></div>`).join("");

function spark(id, values, max) {
  const svg = $(id);
  const v = (values || []).map((x) => (x == null ? 0 : x));
  if (v.length < 2) { svg.querySelector(".line").setAttribute("d", ""); svg.querySelector(".area").setAttribute("d", ""); return; }
  const top = Math.max(max || 0, ...v, 1);
  const pts = v.map((x, i) => [(i / (v.length - 1)) * 100, 30 - (x / top) * 26]);
  const line = pts.map((p, i) => `${i ? "L" : "M"}${p[0].toFixed(2)},${p[1].toFixed(2)}`).join("");
  svg.querySelector(".line").setAttribute("d", line);
  svg.querySelector(".area").setAttribute("d", `${line}L100,32L0,32Z`);
}
function setMetric(key, value, unit, sub, why) {
  $(`mv-${key}`).innerHTML = value == null ? "–" : `${esc(value)}${unit ? `<small>${esc(unit)}</small>` : ""}`;
  $(`ms-${key}`).textContent = sub || "";
  $(`ms-${key}`).title = why || "";
}

function since(t) {
  if (!t) return "";
  const s = Math.max(0, Date.now() / 1000 - t);
  return s < 60 ? "just now" : s < 3600 ? `${fmt(s / 60)} min ago` : `${fmt(s / 3600, 1)} h ago`;
}
function renderConvCache(c) {
  $("cc-card").hidden = !c;
  if (!c) return;
  const pct = (a, b) => (b ? `${Math.min(100, (100 * a) / b)}%` : "0%");
  $("cc-bars").hidden = !c.enabled;
  if (c.enabled) {
    $("cc-slots-text").textContent = `${fmt(c.parked)} / ${fmt(c.slots)}`;
    $("cc-slots-bar").style.width = pct(c.parked, c.slots);
    const budget = c.budget_mib * 1048576;
    $("cc-mem-text").textContent = `${gb(c.bytes)} / ${gb(budget)} GB`;
    $("cc-mem-bar").style.width = pct(c.bytes, budget);
  }
  $("cc-sum").textContent = c.requests ? `${fmt(c.requests_reused)} of ${fmt(c.requests)} requests reused part of their prompt` : "";
  const share = c.prompt_tokens ? ` (${fmt((100 * c.reused_tokens) / c.prompt_tokens)}% of all prompt tokens)` : "";
  const event = c.last_event ? `${c.last_event === "parked" ? "Parked" : "Restored"} ${fmt(c.last_tokens)} tokens, ${since(c.last_at)}` : null;
  facts($("cc-facts"), [
    ["Last request", c.last_prompt != null ? `${fmt(c.last_reused || 0)} of ${fmt(c.last_prompt)} prompt tokens reused` : null],
    ["Reused since start", c.requests ? `${fmt(c.reused_tokens)} tokens${share}` : null],
    ["Parked / restored", c.enabled ? `${fmt(c.parks)} / ${fmt(c.restores)}${c.evictions ? ` · ${fmt(c.evictions)} evicted` : ""}` : null],
    ["Last switch", c.enabled ? event : null],
  ]);
  $("cc-note").textContent = c.enabled
    ? "A request that continues a parked conversation gets its state back instead of reading it again; the oldest goes when the slots or the memory are full."
    : "The engine keeps the last conversation's state, so a follow-up reads only what is new. To keep several conversations (agents taking turns), add \"--conversation-cache-mib\", \"8192\" to the run config's args (docs/DETAILS.md).";
}

function renderTotals(t) {
  if (!t || !t.requests) return "";
  const since = new Date(t.since * 1000).toLocaleString([], {weekday: "short", hour: "2-digit", minute: "2-digit"});
  const read = t.prompt_tokens - t.reused;
  const pSpeed = t.prompt_ms > 0 && read > 0 ? ` at ${fmt(read / (t.prompt_ms / 1000))} tok/s` : "";
  const oSpeed = t.decode_ms > 0 && t.output_tokens > 0 ? ` at ${fmt(t.output_tokens / (t.decode_ms / 1000), 1)} tok/s` : "";
  return `Since ${since}: ${fmt(t.requests)} requests · ${fmt(read)} prompt tokens read${pSpeed} (${fmt(t.reused)} reused) · ` +
         `${fmt(t.output_tokens)} written${oSpeed}`;
}

function pcieLink(hw) {
  const b = hw && hw.gpu_pcie_bottleneck;
  if (b && (b.gen || b.gen_max) && b.width) return { gen: b.gen_max || b.gen, cur: b.gen || null, width: b.width, card: b.card };
  if (!hw) return { gen: null, cur: null, width: null, card: null };
  return { gen: hw.gpu_pcie_gen_max || hw.gpu_pcie_gen || null, cur: hw.gpu_pcie_gen || null, width: hw.gpu_pcie_width || null, card: null };
}
const SPEED_KEPT = 500;
let speedWin = new Map(), speedWinSince = null;
function keepNewest(map, cap) {
  if (map.size <= cap) return map;
  const rows = [...map.values()].sort((a, b) => (a.time || 0) - (b.time || 0));
  return new Map(rows.slice(-cap).map((r) => [r.id, r]));
}
const prefillOf = (r) => (r.prompt_ms > 0 && r.prompt_tokens != null && r.prompt_tokens - (r.reused || 0) > 0
                          ? (r.prompt_tokens - (r.reused || 0)) / (r.prompt_ms / 1000) : null);
function speedRange(rows) {
  const out = {};
  for (const [key, get] of [["decode", (r) => r.decode_tok_s], ["prefill", prefillOf]]) {
    const v = rows.map(get).filter((x) => x != null && x > 0);
    out[key] = v.length ? {min: Math.min(...v), max: Math.max(...v), n: v.length} : null;
  }
  return out;
}
function fillSpeedRange() {
  const range = speedRange([...speedWin.values()]);
  for (const [id, key, d] of [["sr-speed", "decode", 1], ["sr-prefill", "prefill", 0]]) {
    const r = range[key], el = $(id);
    el.textContent = r ? `min ${fmt(r.min, d)} · max ${fmt(r.max, d)}` : "";
    el.title = r ? `The slowest and the fastest of the last ${fmt(r.n)} requests. The server keeps up to 500.` : "";
  }
}
const HW_GAP_S = 2;
let hwWin = [], hwKey = null, hwLast = null;
function hwAverages(samples) {
  let secs = 0, pw = 0, ps = 0;
  const cols = samples.reduce((n, s) => Math.max(n, s.t.length), 0), tw = Array(cols).fill(0), ts = Array(cols).fill(0);
  for (const s of samples) {
    secs += s.w;
    if (s.p != null) { pw += s.w; ps += s.w * s.p; }
    s.t.forEach((x, c) => { if (x != null) { tw[c] += s.w; ts[c] += s.w * x; } });
  }
  return {seconds: secs, power: pw ? ps / pw : null, temps: tw.map((w, c) => (w ? ts[c] / w : null))};
}
function hwSample(win, last, now, hw, working) {
  const w = last == null ? 1 : Math.min(Math.max(now - last, 0), HW_GAP_S);
  if (!working || !w) return win;
  const g = [...(hw.gpus || [])].sort((a, b) => (a.index || 0) - (b.index || 0));
  if (!g.length && hw.gpu_power == null) return win;
  win.push({w, t: g.map((x) => x.temp), p: hw.gpu_power, names: g.map((x) => x.name)});
  return win.length > 21600 ? win.slice(-18000) : win;
}
const spanText = (s) => (s < 90 ? `${fmt(s)} s` : s < 5400 ? `${fmt(s / 60)} min` : `${fmt(s / 3600, 1)} h`);
function sampleHw(hw, working, key) {
  const now = Date.now() / 1000;
  if (hwKey !== key) { hwWin = []; hwKey = key; hwLast = null; }
  hwWin = hwSample(hwWin, hwLast, now, hw, working);
  hwLast = now;
  const avg = hwAverages(hwWin), span = spanText(avg.seconds);
  const pe = $("sr-power");
  if (pe) {
    pe.textContent = avg.power != null ? `avg ${fmt(avg.power)} W` : "";
    pe.title = avg.power != null ? `Average power while the server was working, over the ${span} this page has watched. Idle time is left out.` : "";
  }
  const te = $("sr-temp");
  if (te) {
    const any = avg.temps.some((x) => x != null);
    te.textContent = any ? `avg ${avg.temps.map((x) => (x == null ? "–" : fmt(x))).join(" / ")}` : "";
    const names = hwWin.length ? hwWin[hwWin.length - 1].names : [];
    const detail = avg.temps.map((x, i) => (x == null || !names[i] ? null : `${names[i]}: ${fmt(x)} °C`)).filter(Boolean).join(" · ");
    te.title = any ? `${detail ? detail + "\n" : ""}Average temperature of each card while the server was working, over the ${span} this page has watched. Idle time is left out.` : "";
  }
}
function contextParts(live, eng, last, on) {
  const ctx = eng.max_context || 0;
  let cached = 0, read = 0, answer = 0;
  if (live.state === "reading" || live.state === "generating") {
    const p = live.prompt_tokens || 0;
    cached = Math.min(live.reused || 0, p);
    read = live.state === "generating" ? p - cached
         : Math.min(Math.max(0, (live.prompt_read || 0) - cached), p - cached);
    answer = live.state === "generating" ? Math.max(0, live.generated || 0) : 0;
  } else if (live.state === "idle" && last && !(eng.gen != null && last.gen != null && last.gen !== eng.gen)) {
    cached = (last.prompt_tokens || 0) + (last.output_tokens || 0);
  }
  const used = cached + read + answer, scale = ctx > 0 && used > ctx ? ctx / used : 1;
  const pct = ctx ? Math.round(Math.min(1, used / ctx) * 100) : null;
  return {ctx, cached, read, answer, used, free: Math.max(0, ctx - used), scale, pct,
          tone: ctx > 0 && used > ctx ? "danger" : pct != null && pct >= 85 ? "warn" : "",
          now: on === "reading" ? "read" : on === "generating" ? "answer" : null, queued: on === "queued"};
}
function renderContext(live, eng, last, on) {
  const c = contextParts(live, eng, last, on), ARC = 235.6;
  let at = 0;
  for (const k of ["cached", "read", "answer"]) {
    const len = c.ctx ? ARC * c[k] * c.scale / c.ctx : 0, el = $(`ctx-seg-${k}`);
    el.setAttribute("stroke-dasharray", `${len.toFixed(1)} 314.2`);
    el.setAttribute("stroke-dashoffset", `${(-at).toFixed(1)}`);
    el.style.opacity = len >= 1 ? "1" : "0";
    at += len;
  }
  $("ctx-pct").textContent = c.pct == null ? "–" : `${c.pct}%`;
  $("ctx-pct").dataset.tone = c.tone;
  $("ctx-sub").textContent = c.ctx ? `${kfmt(c.used)} / ${kfmt(c.ctx)}` : "–";
  for (const k of ["cached", "read", "answer", "free"]) {
    $(`ctx-leg-${k}`).textContent = c.ctx || k !== "free" ? kfmt(c[k]) : "–";
    $(`ctx-row-${k}`).classList.toggle("is-now", c.now === k);
  }
  $("ctx-note").hidden = !c.queued;
}
function renderMonitor(live, hw, st, eng, h, last, requests, totals, kept) {
  const lastDecode = last && last.output_tokens > 1 && Number.isFinite(last.decode_tok_s) ? last.decode_tok_s : null;
  const imageNow = false;
  const starting = modelOp === "load" || imageNow || (busy != null && live.state === "unloaded");
  const on = !modelOp && live.queued > 0 ? "queued" : live.state;
  for (const b of document.querySelectorAll("#state-badges .st-badge")) {
    const lit = (b.dataset.s === on || b.dataset.s === live.state) && !(starting && b.dataset.s === "unloaded");
    b.classList.toggle("on", lit);
  }
  const prog = $("state-progress");
  let label = "Waiting for a request", detail = "", pct = 0;
  if (modelOp === "load" || (busy != null && live.state === "unloaded" && !imageNow)) {
    label = "Loading";
    delete prog.dataset.tone;
    detail = "The model is loading.";
  } else if (imageNow && (live.state === "unloaded" || live.state === "reading" || live.state === "generating" || live.state === "idle")) {
    label = live.state === "unloaded" ? "Loading" : "Generating image";
    delete prog.dataset.tone;
    detail = live.state === "unloaded" ? "The model is loading." : "An image is generating. It finishes on its own.";
  } else if (modelOp === "unload") {
    label = "Unloading";
    delete prog.dataset.tone;
    detail = "Freeing the GPU.";
  } else if (live.state === "reading") {
    label = "Reading prompt";
    prog.dataset.tone = "info";
    if (live.prompt_total) {
      pct = (100 * live.prompt_read) / live.prompt_total;
      detail = `${fmt(live.prompt_read)} / ${fmt(live.prompt_total)} tokens · ${fmt(pct)}%`;
    } else {
      detail = `${fmt(live.prompt_tokens)} tokens`;
    }
  } else if (live.state === "generating") {
    label = live.phase ? live.phase[0].toUpperCase() + live.phase.slice(1) : "Generating";
    delete prog.dataset.tone;
    pct = live.max_tokens ? Math.min(100, (100 * live.generated) / live.max_tokens) : 0;
    detail = `${fmt(live.generated)} tokens · ${fmt(live.tok_s, 1)} tok/s`;
  } else if (live.state === "unloaded") {
    label = "Unloaded";
    delete prog.dataset.tone;
    detail = "Send an API request to load the model.";
  } else if (last) {
    delete prog.dataset.tone;
    detail = `last: ${fmt(last.output_tokens)} tokens${lastDecode != null ? ` at ${fmt(lastDecode, 1)} tok/s` : ""}`;
  }
  $("state-label").textContent = label;
  $("state-detail").textContent = detail;
  $("state-bar").style.width = `${pct}%`;
  const avgDecode = totals && totals.decode_ms > 0 && totals.output_tokens > Math.max(1, totals.requests || 0) ? totals.output_tokens / (totals.decode_ms / 1000) : null;
  const readTokens = totals ? totals.prompt_tokens - (totals.reused || 0) : 0;
  const avgPrefill = totals && totals.prompt_ms > 0 && readTokens > 0 ? readTokens / (totals.prompt_ms / 1000) : null;
  const speed = live.state === "generating" ? live.tok_s : avgDecode != null ? avgDecode : lastDecode;
  setMetric("speed", speed == null ? null : fmt(speed, 1), "t/s",
            live.state === "generating" ? "Decode now" : avgDecode != null ? "Decode · run average" : lastDecode != null ? "Decode last request" : "Decode");
  const prefill = live.state !== "idle" ? live.prefill_tok_s_mean
                : avgPrefill != null ? avgPrefill : last && last.prompt_ms > 0 ? Math.max(0, last.prompt_tokens - (last.reused || 0)) / (last.prompt_ms / 1000) : null;
  setMetric("prefill", prefill == null ? null : fmt(prefill), "t/s",
            live.state === "reading" ? "Prefill now" : live.state === "generating" ? "Prefill this request" : avgPrefill != null ? "Prefill · run average" : last ? "Prefill last request" : "Prefill");
  spark("sp-speed", h.tok_s);
  spark("sp-prefill", h.prefill_tok_s_mean);
  if (speedWinSince !== (totals && totals.since)) { speedWin = new Map(); speedWinSince = totals && totals.since;  }
  for (const r of requests) if (r.id != null) speedWin.set(r.id, r);
  speedWin = keepNewest(speedWin, SPEED_KEPT);
  fillSpeedRange();
  const per = (f) => (hw.gpus || []).map((g) => `GPU ${g.index} ${f(g)}`).join(" · ");
  const multi = (hw.gpus || []).length > 1;
  setMetric("gpu", hw.gpu_util == null ? null : fmt(hw.gpu_util), "%",
            multi ? per((g) => (g.util == null ? "–" : `${fmt(g.util)}%`)) : st.gpu_name || (st.gpu_note ? "not available" : ""));
  spark("sp-gpu", h.gpu_util, 100);
  setMetric("vram", hw.gpu_mem_used == null ? null : gb(hw.gpu_mem_used), hw.gpu_mem_total ? `/ ${gb(hw.gpu_mem_total, 0)} GB` : "GB",
            multi ? per((g) => (g.mem_used == null ? "–" : `${gb(g.mem_used)} GB`))
                  : eng.expert_slots ? `${fmt(eng.expert_slots)} experts cached` : (st.gpu_note ? "not available on Windows AMD yet" : ""));
  spark("sp-vram", h.gpu_mem_used, hw.gpu_mem_total);
  const unread = (v) => v == null && !multi && !!st.gpu_note;
  setMetric("temp", hw.gpu_temp == null ? null : fmt(hw.gpu_temp), "°C",
            multi ? per((g) => (g.temp == null ? "–" : `${fmt(g.temp)}°`)) : unread(hw.gpu_temp) ? "not available" : "",
            unread(hw.gpu_temp) ? st.gpu_note : "");
  spark("sp-temp", h.gpu_temp, 90);
  setMetric("power", hw.gpu_power == null ? null : fmt(hw.gpu_power), "W",
            multi ? per((g) => (g.power == null ? "–" : `${fmt(g.power)} W` +
                                             (g.power_limit ? ` of ${fmt(g.power_limit)} W limit` : "")))
                  : hw.gpu_power_limit ? `of ${fmt(hw.gpu_power_limit)} W limit` : unread(hw.gpu_power) ? "not available" : "",
            unread(hw.gpu_power) ? st.gpu_note : "");
  spark("sp-power", h.gpu_power, hw.gpu_power_limit);
  const link = (g) => { const v = g.pcie_gen_max || g.pcie_gen;
                        return v ? `Gen${v}${g.pcie_width ? ` x${g.pcie_width}` +
                               (g.pcie_width_max > g.pcie_width ? ` of x${g.pcie_width_max}` : "") : ""}` : "–"; };
  const slow = multi && hw.gpu_pcie_bottleneck ? hw.gpu_pcie_bottleneck : null;
  const one = slow ? { gen: slow.gen, gen_max: slow.gen_max, width: slow.width, width_max: slow.width_max }
                   : { gen: hw.gpu_pcie_gen, gen_max: hw.gpu_pcie_gen_max, width: hw.gpu_pcie_width, width_max: hw.gpu_pcie_width_max };
  const gen = one.gen_max || one.gen;
  const width = one.width ? `x${one.width}` + (one.width_max > one.width ? ` of x${one.width_max}` : "") : "";
  const rx = hw.gpu_pcie_rx_mb == null ? ""
           : `${fmt(hw.gpu_pcie_rx_mb, hw.gpu_pcie_rx_mb < 10 ? 1 : 0)} MB/s`;
  setMetric("pcie", gen ? `Gen${gen}` : null, width,
            multi ? `${per(link)}${rx ? ` · ${rx} total` : ""}`
                  : rx === "" ? (unread(gen || null) ? "not available" : "") : `to GPU ${rx}` +
                  (hw.gpu_pcie_gen && gen && hw.gpu_pcie_gen < gen ? ` · idle Gen${hw.gpu_pcie_gen}` : ""),
            unread(gen || null) ? st.gpu_note : "");
  spark("sp-pcie", h.gpu_pcie_rx_mb);
  setMetric("cpu", hw.cpu == null ? null : fmt(hw.cpu), "%", st.threads ? `${st.cores ? `${st.cores} cores · ` : ""}${st.threads} threads` : "");
  spark("sp-cpu", h.cpu, 100);
  if (hw.disk_read_mb == null) {
    setMetric("disk", null, "", st.psutil ? "" : "needs psutil (setup installs it)");
  } else {
    const big = hw.disk_read_mb >= 1000;
    setMetric("disk", big ? fmt(hw.disk_read_mb / 1024, 2) : fmt(hw.disk_read_mb, hw.disk_read_mb < 10 ? 1 : 0), big ? "GB/s" : "MB/s",
              hw.disk_write_mb == null ? "" : `write ${fmt(hw.disk_write_mb, 1)} MB/s`);
  }
  spark("sp-disk", h.disk_read_mb);
  sampleHw(hw, !!live.state && live.state !== "idle" && live.state !== "unloaded", `${totals && totals.since}|${eng.model || ""}`);
  $("ml-model").title = "Which model this server runs. Apps ask for it by this exact name.";
  $("mv-model").textContent = eng.model || "–";
  $("mv-model").title = eng.model || "";
  $("ms-model").textContent = [eng.max_context ? `${ctxfmt(eng.max_context)} context` : null,
                               eng.version ? `engine v${eng.version}` : null].filter(Boolean).join(" · ");
  $("ms-model").title = "The context window this model runs with, and the engine's version.";
  const avg = [];
  if (totals && totals.requests) {
    const read = totals.prompt_tokens - totals.reused;
    avg.push(["Decode avg", totals.decode_ms > 0 && totals.output_tokens > Math.max(1, totals.requests || 0) ? `${fmt(totals.output_tokens / (totals.decode_ms / 1000), 1)} t/s` : "–",
              "Average answer speed since the server started: answer tokens divided by the time spent writing them. Waiting in the queue and reading the prompt are not counted."]);
    avg.push(["Prefill avg", totals.prompt_ms > 0 && read > 0 ? `${fmt(read / (totals.prompt_ms / 1000))} t/s` : "–",
              "Average prompt speed since the server started, counting only the tokens that were really read. What came from the cache is left out."]);
    avg.push(["Per request", `${fmt(totals.prompt_tokens / totals.requests)} in · ${fmt(totals.output_tokens / totals.requests, 1)} out`,
              "The average prompt and answer length of one request."]);
    avg.push(["Prompt reused", totals.prompt_tokens ? `${fmt((100 * totals.reused) / totals.prompt_tokens)}%` : "–",
              "How much of each prompt came from the engine's cache instead of being read again. High means follow-ups are fast."]);
    const t0 = new Date(totals.since * 1000).toLocaleTimeString([], {hour: "2-digit", minute: "2-digit"});
    avg.push(["Since", `${t0} · ${fmt(totals.requests)} requests`,
              "When this server began counting, and how many requests it has served. Loading or unloading the model does not reset it."]);
  }
  $("model-facts").innerHTML = avg.length
    ? avg.map(([k, v, tip]) => `<span class="mf-k" title="${esc(tip)}">${esc(k)}</span><span class="mf-v">${esc(v)}</span>`).join("")
    : `<span class="mf-k mf-k--wide">Averages start with the first request.</span>`;
  renderContext(live, eng, last, on);
  const cacheBytes = (eng.expert_cache_mib || 0) * 1048576;
  $("slots-text").textContent = eng.expert_slots ? `${fmt(eng.expert_slots)} · ${gb(cacheBytes)} GB` : "–";
  $("slots-bar").style.width = `${expertsInVramPct(eng, hw)}%`;
  $("ram-text").textContent = hw.ram_total ? `${gb(hw.ram_used)} / ${gb(hw.ram_total, 0)} GB` : "–";
  const ramPct = hw.ram_total ? (100 * hw.ram_used) / hw.ram_total : 0;
  $("ram-bar").style.width = `${ramPct}%`;
  if (ramPct > 92) $("ram-progress").dataset.tone = "danger"; else delete $("ram-progress").dataset.tone;
  $("temp-text").textContent = hw.gpu_temp == null ? "–" : `${fmt(hw.gpu_temp)} °C`;
  $("temp-bar").style.width = hw.gpu_temp == null ? "0%" : `${Math.min(100, hw.gpu_temp)}%`;
  const body = $("req-body");
  const anyHit = requests.some((r) => r.hit_rate != null);
  $("req-hit").hidden = !anyHit;
  if (!requests.length) {
    body.innerHTML = `<tr><td colspan="${anyHit ? 9 : 8}" class="muted">No requests yet</td></tr>`;
  } else {
    const badge = {stop: ["", "Done"], length: ["", "Max tokens"], cancel: ["st-badge--queued", "Stopped"],
                   disconnect: ["st-badge--queued", "Closed"], error: ["st-badge--error", "Error"],
                   timeout: ["st-badge--queued", "Timeout"]};
    body.innerHTML = requests.slice(0, reqShowAll ? requests.length : 12).map((r) => {
      const [cls, text] = badge[r.finish] || ["", r.finish || "–"];
      const t = new Date(r.time * 1000).toLocaleTimeString([], {hour: "2-digit", minute: "2-digit", second: "2-digit"});
      const proj = r.projection == null ? "" : ` <span class="st-badge${r.projection ? " st-badge--reading" : ""}" title="experimental speed projection ${r.projection ? "on" : "off"}">${r.projection ? "ESP" : "stock"}</span>`;
      const hit = r.hit_rate == null ? "–" : `${(r.hit_rate * 100).toFixed(1)}%` +
        (r.pcie_share ? ` <span class="muted" title="routed experts the GPU read over PCIe (--pcie-frac) or another GPU computed">+${(r.pcie_share * 100).toFixed(1)}% PCIe</span>` : "");
      const fresh = r.prompt_tokens == null ? null : Math.max(0, r.prompt_tokens - (r.reused || 0));
      const prefillRate = fresh > 0 && r.prompt_ms > 0 ? fresh / (r.prompt_ms / 1000) : null;
      return `<tr><td>${esc(t)}</td><td><span class="st-badge ${cls}">${esc(text)}</span>${proj}</td><td class="num">${fmt(r.prompt_tokens)}</td>
        <td class="num">${fmt(r.reused)}</td><td class="num">${fmt(r.output_tokens)}</td><td class="num">${fmt(prefillRate)}</td><td class="num">${fmt(r.decode_tok_s, 1)}</td>
        ${anyHit ? `<td class="num">${hit}</td>` : ""}<td class="num">${fmt(r.duration_s, 1)} s</td></tr>`;
    }).join("");
  }
  const all = $("req-all");
  kept = kept == null ? requests.length : kept;
  all.hidden = kept <= 12;
  all.textContent = reqShowAll ? "Show fewer" : `Show all (${kept})`;
  $("req-wrap").classList.toggle("all", reqShowAll);
  $("req-totals").textContent = renderTotals(totals);
}

function facts(el, rows) {
  el.innerHTML = rows.filter((r) => r[1] != null && r[1] !== "").map(([k, v, copy]) =>
    `<dt>${esc(k)}</dt><dd>${copy ? `<code>${esc(v)}</code><button class="st-btn st-btn--icon" data-copy="${esc(v)}" aria-label="Copy">${icon("copy")}</button>` : esc(v)}</dd>`).join("");
}

document.documentElement.dataset.theme = location.search === "?light" ? "light" : "dark";
let fetching = false;
async function refreshMonitor() {
  if (fetching || document.hidden || $("view-monitor").hidden) return;
  fetching = true;
  try {
    const response = await fetch("metrics", {cache: "no-store"});
    if (!response.ok) throw new Error("offline");
    const {mode, engine, hardware, hardware_static, live, history, totals, requests, conversation_cache} = await response.json();
    engine.model = mode === "muse" ? "Muse Glimmer 1.5 · AtomicChat IQ3_S" : mode === "nemochonk" ? "NemoChonk 95B · Heretic" : (mode === "ultra" ? "Qwen4 Unbound" : "Qwen4 Heretic v3") + (mode ? " · " + mode[0].toUpperCase() + mode.slice(1) : "");
    requests.forEach(r => { r.id = r.time; });
    renderMonitor(live, hardware, hardware_static, engine, history, requests[0], requests, totals, requests.length);
    renderConvCache(conversation_cache);
    const n = totals.drafts_offered, k = totals.drafts_accepted;
    $("draft").textContent = engine.drafting === "mtp" ? n ? `MTP · принято ${fmt(k)} из ${fmt(n)} · ${fmt(100*k/n,1)}%` : "MTP · нет данных" : "";
    $("offline").hidden = true;
    $("view-monitor").inert = false;
  } catch {
    $("offline").hidden = false;
    $("view-monitor").inert = true;
    $("draft").textContent = "";
  } finally { fetching = false; }
}
for (const name of ["monitor","experts"]) {
  $(name).onclick = () => {
    for (const id of ["monitor","experts"]) {
      $("view-"+id).hidden = id !== name;
      $(id).setAttribute("aria-pressed", String(id === name));
    }
    if (name === "experts") StrataExperts.start($("view-experts"));
    else { StrataExperts.stop(); refreshMonitor(); }
  };
}
document.addEventListener("keydown", event => {
  if (event.key === "Escape") parent.postMessage("close-strata", location.origin);
});
document.addEventListener("visibilitychange",refreshMonitor);
refreshMonitor();
setInterval(refreshMonitor,2000);
