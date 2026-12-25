# Aperture Lab Keyboard — RGB Visualization Specification

## 1. Objective

Turn our Keychron K1 keyboard into a live visual dashboard for the Radiance AI lab.

The keyboard should communicate GPU utilization, context consumption, inference throughput, backend health and generation state through individually addressable RGB lighting.

The main typing area should simulate an invisible person typing the LLM's output.

Maintain the Aperture Science-inspired blue/orange aesthetic. Keep the implementation lightweight and avoid unnecessary complexity.

## 2. Color palette

| Color | Hex | Purpose |
|---|---|---|
| Aperture blue | `#0088FF` | Thinking, GPU utilization |
| Aperture orange | `#FF8800` | Response generation, context utilization |
| Green | `#00C864` | Backend online, successful completion |
| Red | `#FF3030` | Backend failure, context nearly full |
| Dim blue | `#0A1623` | Inactive keys and background illumination |

The keyboard background should remain very dim. Active keys should stand out clearly.

Brightness values are adjustable during physical testing.

## 3. Keyboard zones

Every key belongs to exactly one visualization zone. Effects must not overwrite keys belonging to another zone.

### 3.1 Escape — Backend health

- Green: Radiance online and healthy.
- Red: Radiance expected to be online but unhealthy.
- Dim blue: Radiance intentionally unloaded or inactive.

Use actual backend health and lifecycle information.

### 3.2 Function row — GPU utilization

Keys: F1 through F12.

- Display GPU utilization as a horizontal blue progress bar.
- F1 represents the beginning of the bar.
- F12 represents the end.
- Range: 0-100%.
- Each key represents approximately 8.33 percentage points.
- Use partial brightness on the boundary key for smooth transitions.
- Inactive keys remain dim blue.
- Update from actual GPU utilization telemetry.
- Apply light smoothing to prevent excessive flickering.

This zone always represents GPU utilization, regardless of Radiance's current state.

### 3.3 Entire number row — Adaptive activity meter

Keys, in order:

`Backtick, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, Minus, Equals, Backspace`

All 14 keys participate in a single continuous progress bar.

Backspace is the final segment. No keys in this row participate in the typewriter animation.

Behavior by state:

| State | Metric | Color |
|---|---|---|
| Idle | No activity | Dim blue |
| Model loading | Actual loading progress, if available | Blue |
| Prefill | Actual prompt processing progress, if available | Blue |
| Thinking | Reasoning tokens per second | Blue |
| Generating | Response tokens per second | Orange |

Throughput scale: 0-200 t/s.

- Each key represents approximately 14.29 t/s.
- At 200 t/s or above, the entire row is illuminated.
- Fill from left to right.
- Use partial brightness on the boundary key.
- Smooth throughput measurements over a short interval.

Do not fabricate loading or prefill progress. If a reliable progress metric is unavailable, leave the row dim until throughput becomes measurable.

### 3.4 Top-right 3×3 cluster — Context utilization

The nine navigation keys in the top-right cluster form a dedicated context meter.

Filling order:

```text
7  8  9
4  5  6
1  2  3
```

Start at the bottom-left key, fill each row from left to right, then move upward.

- Each key represents approximately 11.11% of the context window.
- Calculate utilization relative to the actual active model context limit.
- Do not hardcode a 256K context window.
- Use orange for normal context utilization.
- At 90% utilization or above, change the filled portion to red.
- Use partial brightness on the boundary key.
- Inactive keys remain dim blue.
- Preserve the last known context utilization between requests.

Resolve the actual physical key mapping from OpenRGB's LED enumeration. Do not rely on approximate navigation key labels from our visual mockups.

### 3.5 Main typing area — Aperture Typewriter

All remaining keys participate in the typing simulation, including:

- Letters.
- Punctuation outside the reserved number row.
- Spacebar.
- Enter.
- Tab.
- Shift.
- Ctrl.
- Alt.
- Win.
- Fn.
- Caps Lock.
- Other unreserved typing-area keys.

Behavior:

- Idle: dim blue background.
- Thinking: bright blue simulated keystrokes.
- Generating: bright orange simulated keystrokes.
- Completion: remaining illuminated keys fade back to dim blue.

Use actual streamed reasoning or response characters as the source of the typing effect.

Do not attempt to visualize every generated character. Radiance generates text much faster than a human can type.

Instead:

- Sample recent characters from the active stream.
- Discard skipped characters.
- Never accumulate an animation backlog.
- Scale visual typing speed according to measured inference throughput.
- Use approximately 3-10 visual key activations per second.
- At 120 t/s, target approximately 7 activations per second.
- Fade each activated key over approximately 450 ms.
- Keep only a few keys brightly illuminated simultaneously.

Character mapping:

- Letters activate their corresponding keys.
- Spaces activate Spacebar.
- Newlines activate Enter.
- Tabs activate Tab.
- Uppercase characters can additionally activate Shift.
- Symbols can activate their corresponding unreserved keys.
- Modifier keys without direct character mappings may receive occasional decorative activations.

Never overwrite reserved telemetry keys. Skip characters mapped to reserved keys rather than interrupting their meters.

The animation is purely visual. Do not generate actual keyboard input.

### 3.6 Arrow cluster — Activity spinner

The four arrow keys form a physical activity indicator.

Clockwise sequence:

`Up → Right → Down → Left → Up`

| State | Effect |
|---|---|
| Idle | All four arrows dim blue |
| Thinking | Slow clockwise blue rotation |
| Generating | Fast clockwise orange rotation |
| Successful response completion | One clockwise green sweep, then idle |

Use smooth brightness transitions and a short fading trail between adjacent arrow keys.

Starting animation timings:

- Thinking: approximately 2.4 seconds per revolution.
- Generating: approximately 0.6 seconds per revolution.
- Completion: approximately 1.2 seconds for one revolution.

Completion must be a one-shot effect, not a repeating animation.

Do not implement tool execution tracking, approval detection, agent task completion detection or coding harness integrations.

## 4. State detection

Use the existing lab proxy, Radiance streaming responses and GPU telemetry.

Distinguish thinking from generation using the actual reasoning and response fields exposed by Radiance.

Verify the exact streaming field names against our running backend.

State transitions:

```text
Idle
  → Loading, if required
  → Prefill, if applicable
  → Thinking, if applicable
  → Generating
  → Response completed
  → Idle
```

Not every request will pass through every state.

A successful API response completion is not necessarily the completion of an entire agent task. The green arrow sweep represents response completion only.

For concurrent requests, keep the initial implementation simple: visualize one active response rather than building complex per-user visualization logic.

## 5. Hardware and environment

- Keyboard: Keychron K1.
- OpenRGB device name: `Keychron Gaming Keyboard 1`.
- Connection: USB HID.
- Individual LED control has been verified.
- OpenRGB version: 1.1.
- SDK server: `127.0.0.1:6742`.
- Python SDK environment: `~/.venvs/lab-rgb`.
- Host: Omarchy / Arch Linux.
- Access: SSH only.

Use OpenRGB's actual LED names and indices to construct the physical keyboard mapping.

## 6. Implementation constraints

- Use a persistent OpenRGB SDK connection.
- Do not launch an OpenRGB process for each animation frame.
- Compose all keyboard zones into one RGB frame before sending updates.
- Start with a maximum refresh rate of approximately 20 FPS.
- Reduce refresh rate if necessary to avoid USB latency or typing interference.
- Keep CPU and memory overhead negligible.
- Reuse existing lab infrastructure and dependencies.
- No GUI.
- No broad Pacman updates or repository refreshes.
- No system-wide Python package installations.
- No kernel, bootloader, ROCm or GPU cooling configuration changes.
- Do not restart or unload the active inference backend during development.
- Do not interfere with the PC case RGB controller.
- No unnecessary services, frameworks or abstractions.

## 7. Development and testing

The visual design is agreed upon, but physical calibration is still required.

First implement a standalone keyboard preview capable of simulating:

- Idle.
- Thinking.
- Generating.
- Successful response completion.
- Different GPU utilization values.
- Different context utilization values.
- Different inference throughput values.

Verify that all physical keys are mapped correctly, particularly the top-right 3×3 cluster and modifier keys.

Test brightness, animation timing, refresh rate and normal keyboard responsiveness.

Only after the standalone effects are working satisfactorily should they be connected to live lab telemetry.

Do not create permanent startup services until the physical effects have been approved.

## 8. Acceptance criteria

- Escape correctly indicates Radiance health.
- F1-F12 display GPU utilization.
- All 14 number-row keys, including Backspace, form the activity meter.
- The 3×3 context cluster fills from bottom left to top right.
- Thinking produces blue typewriter animations.
- Generating produces orange typewriter animations.
- Modifier and special keys participate in the typing simulation.
- Reserved telemetry keys are never overwritten by typing effects.
- Arrow animations reflect the active inference state.
- Successful response completion produces exactly one green arrow sweep.
- No animation backlog accumulates.
- Normal keyboard input remains unaffected.
- The implementation remains lightweight and does not interfere with Radiance inference.

**Keep it simple. The goal is a beautiful, responsive physical visualization of our AI lab, not a new monitoring platform.**
