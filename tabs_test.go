package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsRef(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"e1", true},
		{"e418", true},
		{"e9999", true},
		{" e418 ", true},
		{"1", false},
		{"154038208", false},
		{"insta", false},
		{"http://example.com", false},
		{"", false},
		{"e", false},
		{"eabc", false},
		{"e12x", false},
	}

	for _, tt := range tests {
		if got := isRef(tt.input); got != tt.expected {
			t.Errorf("isRef(%q) = %v; want %v", tt.input, got, tt.expected)
		}
	}
}

func TestDomainSlug(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://www.instagram.com/direct/inbox/", "instagram"},
		{"https://kinoya.ae/reservations", "kinoya"},
		{"https://m.youtube.com/watch?v=abc", "youtube"},
		{"chrome://extensions/", "extensions"},
		{"https://www.bbc.co.uk/news", "bbc"},
		{"https://example.me/profile", "example"},
		{"https://sub.domain.example.com/page", "example"},
		{"http://localhost:9222/devtools", "localhost"},
		{"about:blank", "blank"},
		{"", ""},
	}

	for _, tt := range tests {
		if got := domainSlug(tt.url); got != tt.expected {
			t.Errorf("domainSlug(%q) = %q; want %q", tt.url, got, tt.expected)
		}
	}
}

func TestAssignSlugsCollisions(t *testing.T) {
	tabs := []TabInfo{
		{ID: 111, URL: "https://www.instagram.com/direct/inbox/"},
		{ID: 222, URL: "https://kinoya.ae/reservations"},
		{ID: 333, URL: "https://www.instagram.com/explore/"},
	}
	assignSlugs(tabs)

	if tabs[0].Slug != "instagram:1" {
		t.Errorf("tabs[0].Slug = %q; want %q", tabs[0].Slug, "instagram:1")
	}
	if tabs[1].Slug != "kinoya" {
		t.Errorf("tabs[1].Slug = %q; want %q", tabs[1].Slug, "kinoya")
	}
	if tabs[2].Slug != "instagram:2" {
		t.Errorf("tabs[2].Slug = %q; want %q", tabs[2].Slug, "instagram:2")
	}
}

func TestAssignSlugsEmptyURL(t *testing.T) {
	tabs := []TabInfo{{ID: 154038208, URL: ""}}
	assignSlugs(tabs)
	if tabs[0].Slug != "tab-154038208" {
		t.Errorf("Slug = %q; want %q", tabs[0].Slug, "tab-154038208")
	}
}

func fakeTabs() []TabInfo {
	return []TabInfo{
		{Index: 1, ID: 154038208, Title: "Instagram • Messages", URL: "https://www.instagram.com/direct/inbox/", Active: true},
		{Index: 2, ID: 154038209, Title: "Kinoya | Homegrown Izakaya & Ramen", URL: "https://kinoya.ae/reservations"},
		{Index: 3, ID: 154038210, Title: "(1542) MONTAGEM ALQUIMIA", URL: "https://www.youtube.com/watch?v=abc"},
	}
}

func TestResolveFromTabsRawChromeID(t *testing.T) {
	tabs := fakeTabs()
	tab, err := resolveFromTabs(tabs, "154038209")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 154038209 {
		t.Errorf("resolved ID = %d; want 154038209", tab.ID)
	}
}

func TestResolveFromTabsUnknownLargeID(t *testing.T) {
	// Backwards compatibility: unknown IDs > 1000 are passed through directly.
	tab, err := resolveFromTabs(fakeTabs(), "999999999")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 999999999 {
		t.Errorf("resolved ID = %d; want 999999999", tab.ID)
	}
}

func TestResolveFromTabsSmallNumericIDMatch(t *testing.T) {
	tabs := []TabInfo{
		{Index: 1, ID: 42, Title: "Special", URL: "https://special.example/"},
		{Index: 2, ID: 77, Title: "Other", URL: "https://other.example/"},
	}
	tab, err := resolveFromTabs(tabs, "42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 42 {
		t.Errorf("resolved ID = %d; want 42 (exact ID match beats index)", tab.ID)
	}
}

func TestResolveFromTabsIndex(t *testing.T) {
	tabs := fakeTabs()
	for _, sel := range []string{"2", ":2", "#2"} {
		tab, err := resolveFromTabs(tabs, sel)
		if err != nil {
			t.Fatalf("resolveFromTabs(%q) unexpected error: %v", sel, err)
		}
		if tab.ID != 154038209 {
			t.Errorf("resolveFromTabs(%q) resolved ID = %d; want 154038209", sel, tab.ID)
		}
	}
}

func TestResolveFromTabsIndexOutOfRange(t *testing.T) {
	_, err := resolveFromTabs(fakeTabs(), "9")
	if err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Errorf("expected out-of-range error, got: %v", err)
	}
	_, err = resolveFromTabs(fakeTabs(), ":0")
	if err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Errorf("expected out-of-range error, got: %v", err)
	}
}

func TestResolveFromTabsExactSlug(t *testing.T) {
	tab, err := resolveFromTabs(fakeTabs(), "kinoya")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 154038209 {
		t.Errorf("resolved ID = %d; want 154038209", tab.ID)
	}
}

func TestResolveFromTabsSlugCollisionCounters(t *testing.T) {
	tabs := []TabInfo{
		{Index: 1, ID: 111, Title: "IG Inbox", URL: "https://www.instagram.com/direct/inbox/"},
		{Index: 2, ID: 222, Title: "IG Explore", URL: "https://www.instagram.com/explore/"},
	}
	assignSlugs(tabs)

	tab, err := resolveFromTabs(tabs, "instagram:2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 222 {
		t.Errorf("resolved ID = %d; want 222", tab.ID)
	}

	// Bare base slug with multiple hits must fail (anti-hallucination).
	_, err = resolveFromTabs(tabs, "instagram")
	if err == nil || !strings.Contains(err.Error(), "matches 2 tabs") {
		t.Errorf("expected ambiguity error, got: %v", err)
	}
}

func TestResolveFromTabsFuzzyUnique(t *testing.T) {
	tab, err := resolveFromTabs(fakeTabs(), "insta")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 154038208 {
		t.Errorf("resolved ID = %d; want 154038208", tab.ID)
	}
}

func TestResolveFromTabsFuzzyByTitle(t *testing.T) {
	tab, err := resolveFromTabs(fakeTabs(), "montagem")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 154038210 {
		t.Errorf("resolved ID = %d; want 154038210", tab.ID)
	}
}

func TestResolveFromTabsFuzzyAmbiguous(t *testing.T) {
	tabs := []TabInfo{
		{Index: 1, ID: 111, Title: "YouTube Watch", URL: "https://www.youtube.com/watch?v=a"},
		{Index: 2, ID: 222, Title: "YouTube Studio", URL: "https://www.youtube.com/studio"},
	}
	_, err := resolveFromTabs(tabs, "you")
	if err == nil || !strings.Contains(err.Error(), "matches 2 tabs") {
		t.Errorf("expected ambiguity error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "youtube:1") || !strings.Contains(err.Error(), "youtube:2") {
		t.Errorf("ambiguity error should list candidate slugs, got: %v", err)
	}
}

func TestResolveFromTabsNoMatch(t *testing.T) {
	_, err := resolveFromTabs(fakeTabs(), "zzzzzz")
	if err == nil || !strings.Contains(err.Error(), "no open tab matched") {
		t.Errorf("expected no-match error, got: %v", err)
	}
	// The error must list all open tab tags.
	for _, want := range []string{"instagram", "kinoya", "youtube"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("no-match error should list tag %q, got: %v", want, err)
		}
	}
}

func TestResolveFromTabsDefaultPinned(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("SIMO_DIR", tempDir)

	// Pin the YouTube tab (index 3).
	if err := setPinnedTab(154038210); err != nil {
		t.Fatalf("setPinnedTab failed: %v", err)
	}

	tab, err := resolveFromTabs(fakeTabs(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 154038210 {
		t.Errorf("resolved ID = %d; want pinned 154038210", tab.ID)
	}
}

func TestResolveFromTabsDefaultStalePinned(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("SIMO_DIR", tempDir)

	// Pin a tab that is no longer open.
	if err := setPinnedTab(123456789); err != nil {
		t.Fatalf("setPinnedTab failed: %v", err)
	}

	tab, err := resolveFromTabs(fakeTabs(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Falls back to the active tab.
	if tab.ID != 154038208 {
		t.Errorf("resolved ID = %d; want active 154038208", tab.ID)
	}
	// The stale pin must have been cleared.
	if _, err := getPinnedTab(); err == nil {
		t.Errorf("expected stale pinned tab to be cleared")
	}
}

func TestResolveFromTabsDefaultActive(t *testing.T) {
	t.Setenv("SIMO_DIR", t.TempDir()) // no pinned tab

	tab, err := resolveFromTabs(fakeTabs(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tab.ID != 154038208 {
		t.Errorf("resolved ID = %d; want active 154038208", tab.ID)
	}
}

func TestPinnedTabFileLifecycle(t *testing.T) {
	t.Setenv("SIMO_DIR", t.TempDir())

	// Verify no tab pinned initially.
	if _, err := getPinnedTab(); err == nil {
		t.Errorf("expected error for non-existent pinned tab")
	}

	testID := 154038208
	if err := setPinnedTab(testID); err != nil {
		t.Fatalf("setPinnedTab failed: %v", err)
	}

	gotID, err := getPinnedTab()
	if err != nil || gotID != testID {
		t.Errorf("getPinnedTab() = %d, err = %v; want %d", gotID, err, testID)
	}

	// The file must live at <SIMO_DIR>/current_tab.
	if _, err := os.Stat(filepath.Join(getSimoDir(), "current_tab")); err != nil {
		t.Errorf("expected current_tab file to exist: %v", err)
	}

	if err := clearPinnedTab(); err != nil {
		t.Fatalf("clearPinnedTab failed: %v", err)
	}
	if _, err := getPinnedTab(); err == nil {
		t.Errorf("expected error after clearing pinned tab")
	}
	// Clearing again must be a no-op.
	if err := clearPinnedTab(); err != nil {
		t.Errorf("clearPinnedTab should be idempotent, got: %v", err)
	}
}
