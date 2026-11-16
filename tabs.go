package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// TabInfo encapsulates Chrome tab metadata enriched with a 1-based positional
// index and a deterministic domain slug derived from the tab URL.
type TabInfo struct {
	Index  int    `json:"index"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
	Slug   string `json:"slug"`
}

var refRegex = regexp.MustCompile(`^e\d+$`)

// isRef reports whether s is an accessibility element reference (e.g. e418).
func isRef(s string) bool {
	return refRegex.MatchString(strings.TrimSpace(s))
}

// ---------------------------------------------------------------------------
// Domain slug generation
// ---------------------------------------------------------------------------

// publicTLDs holds trailing host labels stripped when deriving a domain slug.
// Compound public suffixes (co.uk, com.au, org.in) resolve naturally because
// every component label is itself a member of this set.
var publicTLDs = map[string]bool{
	"com": true, "org": true, "net": true, "edu": true, "gov": true, "mil": true,
	"int": true, "io": true, "co": true, "me": true, "ai": true, "app": true,
	"dev": true, "info": true, "xyz": true, "biz": true, "online": true,
	"site": true, "shop": true, "store": true, "tech": true, "cloud": true,
	"live": true, "tv": true, "fm": true, "gg": true, "ly": true, "so": true,
	"to": true, "sh": true, "cc": true, "asia": true, "eu": true,
	"ae": true, "sa": true, "qa": true, "kw": true, "bh": true, "om": true,
	"il": true, "lb": true, "jo": true, "tr": true, "eg": true,
	"uk": true, "us": true, "de": true, "fr": true, "es": true, "it": true,
	"nl": true, "be": true, "ch": true, "at": true, "se": true, "no": true,
	"dk": true, "fi": true, "pl": true, "pt": true, "gr": true, "ie": true,
	"cz": true, "ro": true, "hu": true, "ru": true, "ua": true,
	"in": true, "cn": true, "jp": true, "kr": true, "hk": true, "sg": true,
	"my": true, "id": true, "th": true, "vn": true, "ph": true, "pk": true,
	"br": true, "mx": true, "ar": true, "cl": true, "ca": true,
	"au": true, "nz": true, "za": true, "ng": true, "ke": true,
}

// domainSlug derives a clean, deterministic identifier from a tab URL by
// stripping the protocol, common prefixes (www., m.) and public TLD suffixes.
// Examples: https://www.instagram.com/direct/inbox/ -> "instagram",
// https://kinoya.ae/reservations -> "kinoya", chrome://extensions/ -> "extensions".
func domainSlug(rawURL string) string {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return ""
	}

	host := ""
	if u, err := url.Parse(s); err == nil {
		host = u.Hostname()
		if host == "" && u.Opaque != "" {
			// Opaque URLs like about:blank — use the opaque part.
			host = strings.SplitN(u.Opaque, "?", 2)[0]
		}
	}
	if host == "" {
		host = fallbackHost(s)
	}

	host = strings.ToLower(strings.TrimSuffix(host, "."))
	host = strings.TrimPrefix(host, "www.")
	host = strings.TrimPrefix(host, "m.")
	if host == "" {
		return ""
	}

	labels := strings.Split(host, ".")
	// Strip public TLD suffixes from the end (handles co.uk, com.au, ...).
	for len(labels) > 1 && publicTLDs[labels[len(labels)-1]] {
		labels = labels[:len(labels)-1]
	}
	if len(labels) == 0 {
		return ""
	}
	return labels[len(labels)-1]
}

// fallbackHost extracts a host-ish token when net/url cannot parse the URL.
func fallbackHost(s string) string {
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, "@"); i >= 0 {
		s = s[i+1:]
	}
	// Strip a numeric :port suffix.
	if i := strings.LastIndex(s, ":"); i >= 0 && isAllDigits(s[i+1:]) {
		s = s[:i]
	}
	return s
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// assignSlugs computes deterministic domain slugs for tabs in place. When
// multiple tabs share a slug, a 1-based collision counter is appended in tab
// order: instagram:1, instagram:2, ...
func assignSlugs(tabs []TabInfo) {
	base := make([]string, len(tabs))
	counts := make(map[string]int)
	for i := range tabs {
		base[i] = domainSlug(tabs[i].URL)
		if base[i] == "" {
			base[i] = fmt.Sprintf("tab-%d", tabs[i].ID)
		}
		counts[base[i]]++
	}
	seen := make(map[string]int)
	for i := range tabs {
		if counts[base[i]] > 1 {
			seen[base[i]]++
			tabs[i].Slug = fmt.Sprintf("%s:%d", base[i], seen[base[i]])
		} else {
			tabs[i].Slug = base[i]
		}
	}
}

// baseSlug returns the slug without its collision counter suffix.
func baseSlug(slug string) string {
	if i := strings.LastIndex(slug, ":"); i >= 0 {
		return slug[:i]
	}
	return slug
}

// ---------------------------------------------------------------------------
// Session pinning (~/.simo/current_tab)
// ---------------------------------------------------------------------------

// getPinnedTabPath returns the path of the pinned session tab file.
func getPinnedTabPath() string {
	return filepath.Join(getSimoDir(), "current_tab")
}

// getPinnedTab reads the pinned tab ID from ~/.simo/current_tab.
func getPinnedTab() (int, error) {
	data, err := os.ReadFile(getPinnedTabPath())
	if err != nil {
		return 0, err
	}
	id, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, err
	}
	return id, nil
}

// setPinnedTab stores the given tab ID into ~/.simo/current_tab.
func setPinnedTab(tabID int) error {
	return os.WriteFile(getPinnedTabPath(), []byte(strconv.Itoa(tabID)), 0644)
}

// clearPinnedTab removes ~/.simo/current_tab if present.
func clearPinnedTab() error {
	err := os.Remove(getPinnedTabPath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// ---------------------------------------------------------------------------
// Tab resolution engine
// ---------------------------------------------------------------------------

// tabInfosFromData converts a relay query response into indexed, slug-tagged tabs.
func tabInfosFromData(data map[string]interface{}) []TabInfo {
	tabsRaw, ok := data["tabs"].([]interface{})
	if !ok {
		tabsRaw = []interface{}{}
	}
	tabs := make([]TabInfo, 0, len(tabsRaw))
	for _, raw := range tabsRaw {
		tab, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		idF, _ := tab["id"].(float64)
		title, _ := tab["title"].(string)
		turl, _ := tab["url"].(string)
		active, _ := tab["active"].(bool)
		tabs = append(tabs, TabInfo{
			Index:  len(tabs) + 1,
			ID:     int(idF),
			Title:  title,
			URL:    turl,
			Active: active,
		})
	}
	assignSlugs(tabs)
	return tabs
}

// fetchTabs queries the relay server and returns open tabs ordered with
// 1-based indices and deterministic domain slugs.
func fetchTabs(port int) ([]TabInfo, error) {
	data, err := sendCommand(port, map[string]interface{}{"type": "query"})
	if err != nil {
		return nil, fmt.Errorf("failed to query tabs from relay: %w", err)
	}
	return tabInfosFromData(data), nil
}

// formatTabRoster renders a one-line-per-tab roster used in error messages so
// failures always show the user what is actually available (no guessing).
func formatTabRoster(tabs []TabInfo) string {
	var b strings.Builder
	for _, t := range tabs {
		fmt.Fprintf(&b, "  [%d] %-14s (ID %d) %s\n", t.Index, t.Slug, t.ID, t.Title)
	}
	return b.String()
}

// ambiguousTabError builds the anti-hallucination error for a selector that
// matches multiple tabs.
func ambiguousTabError(selector string, candidates []TabInfo) error {
	return fmt.Errorf(
		"selector %q matches %d tabs — be specific, never guessing. Candidates:\n\n%s\nUse the exact slug (e.g. %s), an index ([1]..[%d]), or the raw ID.",
		selector, len(candidates), formatTabRoster(candidates), candidates[0].Slug, candidates[len(candidates)-1].Index,
	)
}

// resolveTabInfo resolves a target string (raw Chrome ID, 1-based index,
// domain slug, fuzzy substring, or empty for pinned/active) into a TabInfo.
func resolveTabInfo(port int, selector string) (TabInfo, error) {
	tabs, err := fetchTabs(port)
	if err != nil {
		return TabInfo{}, err
	}
	if len(tabs) == 0 {
		return TabInfo{}, fmt.Errorf("no open browser tabs found. Open a tab in Chrome or run './simo open <url>'")
	}
	return resolveFromTabs(tabs, selector)
}

// resolveFromTabs applies the resolution precedence to a concrete tab list:
//  1. empty        -> pinned session tab, else active tab, else first tab
//  2. :N / #N      -> strict 1-based index
//  3. numeric      -> raw Chrome ID when > 1000 (or an exact ID match), else 1-based index
//  4. exact slug   -> deterministic domain tag (instagram, instagram:1)
//  5. fuzzy        -> unique case-insensitive substring of a slug or title
//
// Zero or multiple matches fail immediately with an informative roster.
func resolveFromTabs(tabs []TabInfo, selector string) (TabInfo, error) {
	// Ensure slugs are always populated, even for hand-built tab lists.
	assignSlugs(tabs)
	selector = strings.TrimSpace(selector)

	// 1. Zero-arg mode: resolve pinned, then active, then first tab.
	if selector == "" {
		if pinnedID, err := getPinnedTab(); err == nil && pinnedID > 0 {
			for _, t := range tabs {
				if t.ID == pinnedID {
					return t, nil
				}
			}
			// Stale pinned tab (closed by the user); clear it.
			_ = clearPinnedTab()
		}
		for _, t := range tabs {
			if t.Active {
				return t, nil
			}
		}
		return tabs[0], nil
	}

	// 2. Strict index prefix (:N or #N).
	if strings.HasPrefix(selector, ":") || strings.HasPrefix(selector, "#") {
		idx, err := strconv.Atoi(selector[1:])
		if err != nil || idx < 1 || idx > len(tabs) {
			return TabInfo{}, fmt.Errorf(
				"tab index %q out of range (open tabs: 1..%d)\n\nOpen tabs:\n%s",
				selector, len(tabs), formatTabRoster(tabs),
			)
		}
		return tabs[idx-1], nil
	}

	// 3. Numeric: raw Chrome ID first (backwards compatibility), else 1-based index.
	if num, err := strconv.Atoi(selector); err == nil {
		// Chrome tab IDs are 6-9 digits; anything above 1000 is treated as a raw ID.
		if num > 1000 {
			for _, t := range tabs {
				if t.ID == num {
					return t, nil
				}
			}
			// Backwards compatibility: allow acting on an ID not present in the list.
			return TabInfo{ID: num, Title: fmt.Sprintf("Tab #%d", num)}, nil
		}
		// Small numbers that exactly match an existing raw Chrome tab ID win
		// over index resolution.
		for _, t := range tabs {
			if t.ID == num {
				return t, nil
			}
		}
		if num >= 1 && num <= len(tabs) {
			return tabs[num-1], nil
		}
		return TabInfo{}, fmt.Errorf(
			"tab index %d out of range (open tabs: 1..%d)\n\nOpen tabs:\n%s",
			num, len(tabs), formatTabRoster(tabs),
		)
	}

	// 4. Exact domain slug match (including collision counters).
	for _, t := range tabs {
		if strings.EqualFold(t.Slug, selector) {
			return t, nil
		}
	}
	// A bare base slug shared by several tabs is ambiguous (e.g. "instagram"
	// when the tabs are instagram:1 and instagram:2) — never guess.
	var slugHits []TabInfo
	for _, t := range tabs {
		if strings.EqualFold(baseSlug(t.Slug), selector) {
			slugHits = append(slugHits, t)
		}
	}
	if len(slugHits) > 1 {
		return TabInfo{}, ambiguousTabError(selector, slugHits)
	}

	// 5. Fuzzy case-insensitive substring match on slug or tab title.
	low := strings.ToLower(selector)
	var fuzzy []TabInfo
	for _, t := range tabs {
		if strings.Contains(strings.ToLower(baseSlug(t.Slug)), low) ||
			strings.Contains(strings.ToLower(t.Title), low) {
			fuzzy = append(fuzzy, t)
		}
	}
	if len(fuzzy) == 1 {
		return fuzzy[0], nil
	}
	if len(fuzzy) > 1 {
		return TabInfo{}, ambiguousTabError(selector, fuzzy)
	}

	return TabInfo{}, fmt.Errorf(
		"no open tab matched %q. Run './simo status' to view open tabs:\n\n%s",
		selector, formatTabRoster(tabs),
	)
}

// resolveTab resolves a tab selector to a Chrome tab ID.
func resolveTab(port int, selector string) (int, error) {
	tab, err := resolveTabInfo(port, selector)
	if err != nil {
		return 0, err
	}
	return tab.ID, nil
}

// resolveTabForRef resolves the target tab when an element ref was passed
// without a tab selector: it uses the pinned session tab if set, otherwise it
// fails immediately asking the user to pin or specify a tab (never guessing).
func resolveTabForRef(port int) (int, error) {
	tabs, err := fetchTabs(port)
	if err != nil {
		return 0, err
	}
	if pinnedID, perr := getPinnedTab(); perr == nil && pinnedID > 0 {
		for _, t := range tabs {
			if t.ID == pinnedID {
				return t.ID, nil
			}
		}
		_ = clearPinnedTab()
	}
	roster := formatTabRoster(tabs)
	if roster == "" {
		roster = "  (none — the browser has no open tabs)\n"
	}
	return 0, fmt.Errorf(
		"no pinned session tab — run './simo use <tag|index>' first, or pass the tab explicitly (e.g. './simo click instagram e418').\n\nOpen tabs:\n%s",
		roster,
	)
}
