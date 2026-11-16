package main

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var port int

func main() {
	rootCmd.Execute()
}

func getSimoDir() string {
	if d := os.Getenv("SIMO_DIR"); d != "" {
		os.MkdirAll(d, 0755)
		return d
	}
	usr, err := user.Current()
	var dir string
	if err == nil {
		dir = filepath.Join(usr.HomeDir, ".simo")
	} else {
		dir = filepath.Join(os.TempDir(), ".simo")
	}
	os.MkdirAll(dir, 0755)
	return dir
}

var rootCmd = &cobra.Command{
	Use:   "simo",
	Short: "Simo CLI — Agentic Browser Control Orchestrator",
	Long:  `A native Go backend for the Simo extension.`,
}

var (
	jsonFlag        bool
	interactiveFlag bool
	waitFlag        bool
	verifyFlag      bool
	clearFlag       bool
	timeoutFlag     int
	outputFlag      string
	refFlag         string
)

// mustResolveTab resolves a tab selector (raw ID, index, domain slug, or
// fuzzy substring) to a Chrome tab ID, exiting with an informative error on failure.
func mustResolveTab(selector string) int {
	id, err := resolveTab(port, selector)
	if err != nil {
		color.Red("Error: %v\n", err)
		os.Exit(1)
	}
	return id
}

// mustResolveTabInfo resolves a tab selector to full TabInfo (for display).
func mustResolveTabInfo(selector string) TabInfo {
	tab, err := resolveTabInfo(port, selector)
	if err != nil {
		color.Red("Error: %v\n", err)
		os.Exit(1)
	}
	return tab
}

// mustResolveTabForRef resolves the session-pinned tab for ref-only commands
// (e.g. './simo click e418'), or prompts the user to pin/specify a tab.
func mustResolveTabForRef() int {
	id, err := resolveTabForRef(port)
	if err != nil {
		color.Red("Error: %v\n", err)
		os.Exit(1)
	}
	return id
}

// resolveTarget picks the right resolution strategy: ref-only invocations use
// the pinned session tab, explicit selectors use the full resolution engine.
func resolveTarget(selector string) int {
	if selector == "" {
		return mustResolveTabForRef()
	}
	return mustResolveTab(selector)
}

func init() {
	rootCmd.PersistentFlags().IntVarP(&port, "port", "p", 8765, "port for the relay server")

	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(runServeCmd)
	rootCmd.AddCommand(stopCmd)

	statusCmd := &cobra.Command{Use: "status", Short: "Show open browser tabs with domain tags and indices", Run: func(cmd *cobra.Command, args []string) { runClientStatus(port, jsonFlag) }}
	statusCmd.Flags().BoolVar(&jsonFlag, "json", false, "Output as JSON")
	rootCmd.AddCommand(statusCmd)

	// --- simo use [tag|index|id] ---
	useCmd := &cobra.Command{Use: "use [tag|index|id]", Short: "Pin a tab as the session default (by tag, index, or raw ID)", Args: cobra.MaximumNArgs(1), Run: func(cmd *cobra.Command, args []string) {
		if clearFlag || (len(args) > 0 && args[0] == "clear") {
			_ = clearPinnedTab()
			color.Green("[Simo] Cleared pinned tab. The active tab will be used by default.\n")
			return
		}
		if len(args) == 0 {
			pinnedID, err := getPinnedTab()
			if err != nil || pinnedID == 0 {
				color.Yellow("[Simo] No pinned tab. The active tab is used by default.\n")
				return
			}
			tabs, ferr := fetchTabs(port)
			if ferr != nil {
				color.Red("Error: %v\n", ferr)
				os.Exit(1)
			}
			for _, t := range tabs {
				if t.ID == pinnedID {
					color.Cyan("[Simo] Currently pinned: [%d] %s (ID %d)\n", t.Index, t.Slug, t.ID)
					return
				}
			}
			color.Yellow("[Simo] Pinned tab (ID %d) is no longer open. Run './simo use <tag|index>' to re-pin.\n", pinnedID)
			return
		}
		tab := mustResolveTabInfo(args[0])
		if err := setPinnedTab(tab.ID); err != nil {
			color.Red("Error pinning tab: %v\n", err)
			os.Exit(1)
		}
		color.Green("[Simo] Pinned [%d] %s (ID %d) as the session default.\n", tab.Index, tab.Slug, tab.ID)
	}}
	useCmd.Flags().BoolVar(&clearFlag, "clear", false, "Clear the currently pinned tab")
	rootCmd.AddCommand(useCmd)

	// --- simo open [url] ---
	openCmd := &cobra.Command{Use: "open [url]", Short: "Open a new tab and pin it as the session default", Args: cobra.MaximumNArgs(1), Run: func(cmd *cobra.Command, args []string) {
		u := "about:blank"
		if len(args) > 0 {
			u = args[0]
		}
		runClientOpen(port, u)
	}}
	rootCmd.AddCommand(openCmd)

	// --- simo nav [tab] <url> ---
	navCmd := &cobra.Command{Use: "nav [tab] <url>", Short: "Navigate a tab to URL (tab optional)", Args: cobra.RangeArgs(1, 2), Run: func(cmd *cobra.Command, args []string) {
		target, url := "", args[0]
		if len(args) == 2 {
			target, url = args[0], args[1]
		}
		id := mustResolveTab(target)
		runClientNav(port, id, url)
	}}
	rootCmd.AddCommand(navCmd)

	// --- simo snap [tab] ---
	snapCmd := &cobra.Command{Use: "snap [tab]", Short: "Get accessibility snapshot (tab optional)", Args: cobra.MaximumNArgs(1), Run: func(cmd *cobra.Command, args []string) {
		target := ""
		if len(args) > 0 {
			target = args[0]
		}
		id := mustResolveTab(target)
		runClientSnap(port, id, refFlag, interactiveFlag)
	}}
	snapCmd.Flags().StringVar(&refFlag, "ref", "", "Zoom into a specific ref")
	snapCmd.Flags().BoolVar(&interactiveFlag, "only-interactive", false, "Only show interactive elements")
	rootCmd.AddCommand(snapCmd)

	// --- simo shot [tab] ---
	shotCmd := &cobra.Command{Use: "shot [tab]", Short: "Take a screenshot (tab optional)", Args: cobra.MaximumNArgs(1), Run: func(cmd *cobra.Command, args []string) {
		target := ""
		if len(args) > 0 {
			target = args[0]
		}
		id := mustResolveTab(target)
		runClientShot(port, id, outputFlag)
	}}
	shotCmd.Flags().StringVarP(&outputFlag, "output", "o", "screenshot.png", "Output file path")
	rootCmd.AddCommand(shotCmd)

	// --- simo click [tab] <ref> ---
	clickCmd := &cobra.Command{Use: "click [tab] <ref>", Short: "Click element by ref (tab optional)", Args: cobra.RangeArgs(1, 2), Run: func(cmd *cobra.Command, args []string) {
		target, ref := "", args[0]
		if !isRef(args[0]) {
			target = args[0]
			if len(args) < 2 {
				color.Red("Error: missing element ref (e.g. './simo click %s e418')\n", args[0])
				os.Exit(1)
			}
			ref = args[1]
		}
		id := resolveTarget(target)
		runClientClick(port, id, ref, waitFlag, verifyFlag)
	}}
	clickCmd.Flags().BoolVar(&waitFlag, "wait", false, "Wait for element before clicking")
	clickCmd.Flags().BoolVar(&verifyFlag, "verify", false, "Verify if click updated state")
	rootCmd.AddCommand(clickCmd)

	// --- simo hover [tab] <ref> ---
	hoverCmd := &cobra.Command{Use: "hover [tab] <ref>", Short: "Hover over element (tab optional)", Args: cobra.RangeArgs(1, 2), Run: func(cmd *cobra.Command, args []string) {
		target, ref := "", args[0]
		if !isRef(args[0]) {
			target = args[0]
			if len(args) < 2 {
				color.Red("Error: missing element ref (e.g. './simo hover %s e418')\n", args[0])
				os.Exit(1)
			}
			ref = args[1]
		}
		id := resolveTarget(target)
		runClientHover(port, id, ref, waitFlag)
	}}
	hoverCmd.Flags().BoolVar(&waitFlag, "wait", false, "Wait for element before hovering")
	rootCmd.AddCommand(hoverCmd)

	// --- simo wait [tab] <ref> ---
	waitCmd := &cobra.Command{Use: "wait [tab] <ref>", Short: "Wait for element (tab optional)", Args: cobra.RangeArgs(1, 2), Run: func(cmd *cobra.Command, args []string) {
		target, ref := "", args[0]
		if !isRef(args[0]) {
			target = args[0]
			if len(args) < 2 {
				color.Red("Error: missing element ref (e.g. './simo wait %s e418')\n", args[0])
				os.Exit(1)
			}
			ref = args[1]
		}
		id := resolveTarget(target)
		runClientWait(port, id, ref, timeoutFlag)
	}}
	waitCmd.Flags().IntVar(&timeoutFlag, "timeout", 10000, "Timeout in ms")
	rootCmd.AddCommand(waitCmd)

	// --- simo wait-text [tab] <text> ---
	waitTextCmd := &cobra.Command{Use: "wait-text [tab] <text>", Short: "Wait for text to appear (tab optional)", Args: cobra.RangeArgs(1, 2), Run: func(cmd *cobra.Command, args []string) {
		target, text := "", args[0]
		if len(args) == 2 {
			target, text = args[0], args[1]
		}
		id := mustResolveTab(target)
		runClientWaitText(port, id, text, timeoutFlag)
	}}
	waitTextCmd.Flags().IntVar(&timeoutFlag, "timeout", 10000, "Timeout in ms")
	rootCmd.AddCommand(waitTextCmd)

	// --- simo type [tab] <ref> <text> ---
	typeCmd := &cobra.Command{Use: "type [tab] <ref> <text>", Short: "Type text into element (tab optional)", Args: cobra.RangeArgs(2, 3), Run: func(cmd *cobra.Command, args []string) {
		target, ref, text := "", "", ""
		if isRef(args[0]) {
			ref, text = args[0], args[1]
		} else {
			if len(args) < 3 {
				color.Red("Error: expected './simo type <tab> <ref> <text>' (e.g. './simo type instagram e12 \"hello\"')\n")
				os.Exit(1)
			}
			target, ref, text = args[0], args[1], args[2]
		}
		id := resolveTarget(target)
		runClientType(port, id, ref, text, waitFlag)
	}}
	typeCmd.Flags().BoolVar(&waitFlag, "wait", false, "Wait for element before typing")
	rootCmd.AddCommand(typeCmd)

	// --- simo exec [tab] <code> ---
	execCmd := &cobra.Command{Use: "exec [tab] <code>", Short: "Run JS code (tab optional)", Args: cobra.RangeArgs(1, 2), Run: func(cmd *cobra.Command, args []string) {
		target, code := "", args[0]
		if len(args) == 2 {
			target, code = args[0], args[1]
		}
		id := mustResolveTab(target)
		runClientExec(port, id, code)
	}}
	rootCmd.AddCommand(execCmd)

	// --- simo scroll [tab] <delta> ---
	scrollCmd := &cobra.Command{Use: "scroll [tab] <delta>", Short: "Scroll the page (tab optional)", Args: cobra.RangeArgs(1, 2), Run: func(cmd *cobra.Command, args []string) {
		target, deltaStr := "", args[0]
		if len(args) == 2 {
			target, deltaStr = args[0], args[1]
		}
		delta, _ := strconv.Atoi(deltaStr)
		id := mustResolveTab(target)
		runClientScroll(port, id, delta, refFlag)
	}}
	scrollCmd.Flags().StringVar(&refFlag, "ref", "", "Optional ref to scroll inside")
	rootCmd.AddCommand(scrollCmd)

	// --- simo drag [tab] <from> <to> ---
	dragCmd := &cobra.Command{Use: "drag [tab] <from> <to>", Short: "Drag element (tab optional)", Args: cobra.RangeArgs(2, 3), Run: func(cmd *cobra.Command, args []string) {
		target, from, to := "", "", ""
		if isRef(args[0]) {
			from, to = args[0], args[1]
		} else {
			if len(args) < 3 {
				color.Red("Error: expected './simo drag <tab> <fromRef> <toRef>'\n")
				os.Exit(1)
			}
			target, from, to = args[0], args[1], args[2]
		}
		id := resolveTarget(target)
		runClientDrag(port, id, from, to)
	}}
	rootCmd.AddCommand(dragCmd)

	// --- simo grid [tab] <gridRef> <query> ---
	gridCmd := &cobra.Command{Use: "grid [tab] <gridRef> <query>", Short: "Solve a grid (tab optional)", Args: cobra.RangeArgs(2, 3), Run: func(cmd *cobra.Command, args []string) {
		target, gridRef, query := "", "", ""
		if isRef(args[0]) {
			gridRef, query = args[0], args[1]
		} else {
			if len(args) < 3 {
				color.Red("Error: expected './simo grid <tab> <gridRef> <query>'\n")
				os.Exit(1)
			}
			target, gridRef, query = args[0], args[1], args[2]
		}
		id := resolveTarget(target)
		runClientGrid(port, id, gridRef, query)
	}}
	rootCmd.AddCommand(gridCmd)

	// --- simo raw-click [tab] <x> <y> ---
	rawClickCmd := &cobra.Command{Use: "raw-click [tab] <x> <y>", Short: "Raw CDP click at coordinates (tab optional)", Args: cobra.RangeArgs(2, 3), Run: func(cmd *cobra.Command, args []string) {
		target, xStr, yStr := "", "", ""
		if len(args) == 2 {
			xStr, yStr = args[0], args[1]
		} else {
			target, xStr, yStr = args[0], args[1], args[2]
		}
		x, _ := strconv.Atoi(xStr)
		y, _ := strconv.Atoi(yStr)
		id := mustResolveTab(target)
		runClientRawClick(port, id, x, y)
	}}
	rootCmd.AddCommand(rawClickCmd)

	diagCmd := &cobra.Command{Use: "diag", Short: "Get extension diagnostic state", Run: func(cmd *cobra.Command, args []string) { runClientDiag(port) }}
	rootCmd.AddCommand(diagCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the WebSocket relay server in the background",
	Run: func(cmd *cobra.Command, args []string) {
		simoDir := getSimoDir()
		logFile := filepath.Join(simoDir, "relay.log")
		pidFile := filepath.Join(simoDir, "relay.pid")

		if pidBytes, err := os.ReadFile(pidFile); err == nil {
			pid, _ := strconv.Atoi(string(pidBytes))
			process, err := os.FindProcess(pid)
			if err == nil && process.Signal(syscall.Signal(0)) == nil {
				color.Yellow("[Simo] Relay server is already running (PID %d)", pid)
				return
			}
		}

		color.Cyan("[Simo] Starting native Go relay server on ws://127.0.0.1:%d...", port)

		ex, _ := os.Executable()
		c := exec.Command(ex, "run-serve", strconv.Itoa(port))
		c.SysProcAttr = &syscall.SysProcAttr{
			Setsid: true,
		}

		outFile, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err == nil {
			c.Stdout = outFile
			c.Stderr = outFile
		}

		err = c.Start()
		if err != nil {
			color.Red("Failed to start server: %v", err)
			return
		}

		os.WriteFile(pidFile, []byte(strconv.Itoa(c.Process.Pid)), 0644)

		color.Green("[Simo] Server started in background (PID %d).", c.Process.Pid)
		color.Yellow("Logs: %s", logFile)
	},
}

// Internal command to actually run the server process
var runServeCmd = &cobra.Command{
	Use:    "run-serve [port]",
	Hidden: true,
	Run: func(cmd *cobra.Command, args []string) {
		p := 8765
		if len(args) > 0 {
			p, _ = strconv.Atoi(args[0])
		}
		startServer(p)
	},
}

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the background relay server",
	Run: func(cmd *cobra.Command, args []string) {
		simoDir := getSimoDir()
		pidFile := filepath.Join(simoDir, "relay.pid")

		pidBytes, err := os.ReadFile(pidFile)
		if err != nil {
			color.Yellow("[Simo] Relay server is not running (no pid file found).")
			return
		}

		pid, _ := strconv.Atoi(string(pidBytes))
		process, err := os.FindProcess(pid)
		if err == nil {
			err = process.Kill()
			if err == nil {
				color.Green("[Simo] Stopped relay server (PID %d).", pid)
			} else {
				color.Red("[Simo] Failed to stop process: %v", err)
			}
		}
		os.Remove(pidFile)
	},
}
