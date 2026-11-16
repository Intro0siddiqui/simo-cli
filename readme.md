# Simo CLI — Agentic Browser Control

Remote Chrome tab monitor and controller — query and manipulate open tabs from your terminal via a native Go WebSocket relay. Designed for high-stakes agentic automation.

## Quick Start

1. **Build the CLI**:
   ```bash
   go build -o simo .
   ```

2. **Load the extension in Chrome**:
   1. Navigate to `chrome://extensions`
   2. Enable **Developer mode**
   3. Click **Load unpacked** → select the `extension` directory inside this project

## Usage

The `simo` command is your unified entry point for monitoring and control. Every tab-targeting command accepts a **selector** — a raw Chrome ID, a 1-based index, a domain slug, or a fuzzy substring — and the tab argument is optional (defaults to the pinned/active tab).

| Command | Description |
|---|---|
| `./simo serve` | Start the native Go WebSocket relay server (background) |
| `./simo stop` | Stop the relay server |
| `./simo status` | Show open tabs (indexed, domain-tagged roster) |
| `./simo use [tab]` | Pin a tab as the session default (`use clear` to unpin) |
| `./simo snap [tab] [--ref eN]` | **Adaptive Lens**: High-res snapshot (zoom into ref) |
| `./simo click [tab] <ref> [--verify]` | **Verified Strike**: Click and confirm state change |
| `./simo grid [tab] <ref> "Query"` | **Grid-Solver**: Atomic row-by-row interaction |
| `./simo scroll [tab] <delta>` | **Viewport Control**: Scroll page or element |
| `./simo wait [tab] <ref>` | Wait for element to appear/become actionable |
| `./simo wait-text [tab] <text>` | Wait for specific text to appear in AXTree |
| `./simo shot [tab] [-o path]` | Take a screenshot (PNG) |
| `./simo hover [tab] <ref>` | Hover an element to reveal hidden menus |
| `./simo type [tab] <ref> <text>` | **Human-Paced**: Type with randomized delays |
| `./simo drag [tab] <from> <to>` | Physical drag-and-drop interaction |
| `./simo nav [tab] <url>` | Navigate a tab to a new URL |
| `./simo open <url>` | Open a new tab (auto-pins it as the session default) |
| `./simo exec [tab] "<code>"` | Execute arbitrary JavaScript |

## Tab Targeting (v2.0)

No more 9-digit Chrome IDs. Tabs are resolved by the engine in `tabs.go` in this order:

1. **Raw Chrome ID** — any number `> 1000` (100% backwards compatible with old scripts).
2. **1-based index** — `1`, `2`, or strict `:1` / `#1` prefixes, as shown in `simo status`.
3. **Domain slug** — derived deterministically from the URL (`https://www.instagram.com/...` ➔ `instagram`; `kinoya.ae` ➔ `kinoya`; `chrome://extensions/` ➔ `extensions`). Duplicate domains get counters: `instagram:1`, `instagram:2`.
4. **Fuzzy substring** — unique case-insensitive match on slug or title (`insta` ➔ `instagram`).

**Anti-hallucination guardrails**: a selector matching **zero** tabs fails immediately (listing all open tags); a selector matching **multiple** tabs fails (listing the conflicting candidates). Simo never guesses.

**Session pinning**: `./simo use instagram` pins a tab in `~/.simo/current_tab`; every subsequent command targets it when the tab argument is omitted (`./simo click e418`). `./simo open <url>` auto-pins the newly opened tab. `./simo use clear` unpins.

```bash
./simo status                 # [1] instagram   [2] kinoya   [3] youtube
./simo snap 1                 # snapshot of tab [1]
./simo snap instagram         # snapshot by domain slug
./simo click instagram e418   # click on a specific tab
./simo use 3                  # pin session tab
./simo click e12              # ref-only: resolved against the pinned tab
```


### Advanced Capabilities (v1.9.9+)

1.  **The Adaptive Lens**: Use the `--ref` flag on `snap` to perform a targeted "Zoom". This bypasses standard depth limits to resolve deeply nested elements (like individual items in a complex grid) with 100% fidelity.
2.  **Grid-Solver Logic**: The `grid` command automates the "Strike" protocol for surveys. It identifies rows inside a container and systematically clicks columns matching your semantic query (e.g., "Highly Likely").
3.  **Closed-Loop Verification**: Use the `--verify` flag on `click` to eliminate "False Positives." Simo will re-scan the AXTree after the click to ensure the checkbox/radio was actually registered.
4.  **Human-like Pacing**: Every interaction now uses randomized `mousePressed` and `mouseReleased` jitter (40ms-100ms) to bypass basic bot-detection pattern matching.

## Architecture

```
Chrome (CDP) ◄──► Extension ◄──WS:8765──► Simo Go Relay ◄──► Simo CLI
```

- **background.js** — The "Nervous System" (CDP bridge)
- **axtree.js** — The "Visual Cortex" (Semantic filtration)
- **relay.go** — The "Relay" (Native Go WebSocket gateway)
- **main.go** — The "Brain" (Cross-platform CLI orchestrator)

## Documentation
- [Agent Protocol](.agents/AGENTS.md) — Technical guide for AI and Human developers.
