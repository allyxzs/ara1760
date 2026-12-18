# ARA 1760 — Brazilian Jiu-Jitsu Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1760 logo">

> Positions, guards and a game plan on one mat.

## What it does

Builds a BJJ session game plan by belt (1 white – 5 black), minutes, preferred guard (closed, open, half, butterfly) and goal (sweeps, submissions, escapes or control). A catalog of 22 positions carries minimum belt, drill minutes and a control score; the plan starts from your guard, always guarantees at least two escapes, then chains goal and guard-affinity positions inside the time budget, between a movement warm-up and a breathing cool-down. The hero maps the chain as numbered nodes on the mat.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, deterministic)

```console
$ ./bin/ara1760 demo
ARA 1760 Brazilian Jiu-Jitsu Planner | positions=9 | minutes_used=60 | escapes=3 | chain_score=64
 1. pos_warmup_movement          5 min
 2. pos_closed_guard             8 min
 3. pos_guard_retention          6 min
 4. pos_bridge_escape            5 min
 5. pos_hip_bump_sweep           5 min
 6. pos_scissor_sweep            6 min
 7. pos_butterfly_sweep          6 min
 8. pos_old_school_sweep         6 min
 9. pos_triangle                 6 min
10. pos_hip_escape               5 min
11. pos_breathing                2 min
note: note_tap
note: note_hygiene
```

## Run it

```console
./bin/ara1760 serve        # http://127.0.0.1:17600
./bin/ara1760 plan exemplo/bjj.json
./bin/ara1760 grafico assets/grafico.svg
make check
```

Local only: the server binds to `127.0.0.1:17600`. No network calls, no telemetry, no dependencies — Go standard library only. The web UI is fully trilingual (EN/PT/ES selector, preference saved in your browser, English by default).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1760","porta":17600}` · `GET /api/demo` · `POST /api/plan` with the example JSON.

## Tests

`make check` runs the test suite (including trilingual UI/README coverage), regenerates the chart and diffs it byte-for-byte, and runs the demo plus the main command on the bundled example.

## Privacy

Everything runs on your machine. Your data never leaves `127.0.0.1`; the only stored preference is the UI language in localStorage.

## Honest limits

A planner cannot feel pressure, timing or a partner's intentions, and scores are teaching heuristics. Train under a qualified instructor, tap early, respect hygiene rules, and never crank submissions — this is a planning aid, not medical or coaching advice.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
