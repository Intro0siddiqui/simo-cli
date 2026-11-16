# Working as a Simo Agent

This guide is for AI agents (like me) and developers who are tasked with maintaining or extending the **Simo CLI** codebase.

## 1. The Nervous System (`extension/background.js`)
*   **The Relay**: All commands from the CLI enter through the `onMessage` handler. 
*   **CDP Dominance**: Prefer `chrome.debugger.sendCommand` over `chrome.scripting.executeScript` whenever possible. It is more robust against Content Security Policies (CSP).
*   **Target Resolution**: Before acting, always call `resolveTarget(tabId, ref)`. This handles the self-healing logic and ensures you are clicking where you think you are.

## 2. The Visual Cortex (`extension/axtree.js`)
*   **Depth Matters**: The default depth is 30. Do not reduce this, as modern SPAs (Instagram/LinkedIn) often bury actionable elements 20+ levels deep.
*   **Box Data**: Any changes to the tree walker must preserve the `box` model calculation, as the `click` and `hover` commands rely on these coordinates.

## 3. Interaction Protocol
*   **Tab Resolution**: `[tab]` is optional in every command — resolve by raw Chrome ID (>1000), 1-based index, domain slug (`instagram`, `instagram:2`), or unique fuzzy substring. Pin a session tab with `simo use`. Ambiguous selectors fail with candidate lists; Simo never guesses (engine lives in `tabs.go`).
*   **Adaptive Lens (Zoom)**: Use `simo snap [tab] --ref <ref>` to dive into complex subtrees. This bypasses the global `MAX_DEPTH` and performs a high-resolution walk (Depth 100) on the target.
*   **Grid-Strike**: Use `simo grid [tab] <grid_ref> "Column Name"` for massive datasets. This iterates row-by-row with human-like pacing and semantic matching.
*   **Verified Clicks**: Always prefer `simo click [tab] <ref> --verify` for mission-critical interactions. This re-scans the AXTree to confirm the state actually changed.
*   **Scrolling**: If an element is off-screen, use `simo scroll [tab] <delta>` to bring it into the viewport before clicking.

## 4. Debugging the Relay
*   If commands are timing out, check the relay.log in the ~/.simo directory.
*   Ensure the extension is loaded in "Developer Mode" and the background service worker is active.
*   **Switch Scoping**: When adding new actions to `background.js`, always wrap `case` logic in `{}` blocks to avoid variable redeclaration errors.

## 5. Coding Standards
*   **ES Modules**: The extension uses standard ES Modules (`import/export`). 
*   **Go Synchronization**: If you modify client logic or server protocols, you MUST also update `main.go`, `relay.go`, `client.go`, or `tabs.go` and run `go build -o simo .` to keep the binary in sync.

## 6. Roadmap (Deferred Skills)

| Priority | Skill | Description |
|----------|-------|-------------|
| 🔴 High | **Visual Verification Loop** | Implement an automatic `shot` + AI-analysis step after every `click` to ensure the interaction had the intended effect. |
| 🟡 Medium | **Hardware-Pulse** | Implement `mousePressed` + hold + `mouseReleased` with randomized jitter for anti-bot. |
| 🟢 Low | **Multi-Tab Concurrency** | Verified functional during stress tests. |
| 🟢 Low | **User Guide Expansion** | (Done) Created `troubleshooting.md`. |
