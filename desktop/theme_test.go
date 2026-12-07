package main

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The palette takes the desktop's accent, with dark text on a light one, and keeps its own blue
// where the desktop has none.
func TestPaletteFollowsTheDesktopAccent(t *testing.T) {
	var got *palette
	tt := ui.NewTester(func(c *ui.Context) { got = colors(c) }, 100, 100)
	tt.Frame()
	if got != &lightPalette {
		t.Fatalf("no accent: got %+v", got.Accent)
	}
	purple := ui.RGB(149, 61, 150)
	tt.SetPreferences(ui.Preferences{Accent: purple, TextScale: 1})
	tt.Frame()
	if got.Accent != purple || got.Selection == lightPalette.Selection || got.AccentText != lightPalette.AccentText {
		t.Errorf("purple: accent %+v, selection %+v, text %+v", got.Accent, got.Selection, got.AccentText)
	}
	tt.SetDark(true)
	tt.Frame()
	if got.Accent != purple || got.Window != darkPalette.Window {
		t.Errorf("dark purple: accent %+v, window %+v", got.Accent, got.Window)
	}
	yellow := ui.RGB(255, 204, 0)
	tt.SetPreferences(ui.Preferences{Accent: yellow, TextScale: 1})
	tt.Frame()
	if got.AccentText != ui.Hex("#000000") {
		t.Errorf("yellow: text %+v", got.AccentText)
	}
}

func TestFontSizeScaleAndStepping(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	prefs.loadFrom(path)

	var gotScale, gotBody, gotHeight float32
	tt := ui.NewTester(func(c *ui.Context) {
		applyTheme(c)
		gotScale = scaleOf(c)
		gotBody = fontSize(c, textBody)
		gotHeight = scaledUp(c, 24)
	}, 200, 100)
	tt.Frame()
	if gotScale != 1 || gotBody != textBody || gotHeight != 24 {
		t.Fatalf("default: scale=%v body=%v height=%v", gotScale, gotBody, gotHeight)
	}

	// Small shrinks text while keeping control heights at least their base size.
	small := "small"
	prefs.update(PreferencesPatch{FontSize: &small})
	tt.Frame()
	if gotScale != 0.9 || gotBody != textBody*0.9 || gotHeight != 24 {
		t.Errorf("small: scale=%v body=%v height=%v", gotScale, gotBody, gotHeight)
	}

	// Extra Large scales both text and tight control heights, and combines with OS TextScale.
	xl := "extraLarge"
	prefs.update(PreferencesPatch{FontSize: &xl})
	tt.SetPreferences(ui.Preferences{TextScale: 1.25})
	tt.Frame()
	if want := float32(1.3 * 1.25); gotScale != want || gotBody != textBody*want || gotHeight <= 24 {
		t.Errorf("xl+os: scale=%v (want %v) body=%v height=%v", gotScale, want, gotBody, gotHeight)
	}

	// Unknown values normalize to default and persist across reloads.
	bogus := "giant"
	prefs.update(PreferencesPatch{FontSize: &bogus})
	if got := prefs.get().FontSize; got != "" {
		t.Errorf("bogus normalized to %q, want empty", got)
	}
	large := "large"
	prefs.update(PreferencesPatch{FontSize: &large})
	prefs.loadFrom(path)
	if got := prefs.get().FontSize; got != "large" || prefs.fontScale() != 1.15 {
		t.Errorf("reloaded fontSize=%q scale=%v", got, prefs.fontScale())
	}

	// Stepping moves cleanly through presets and stops at both ends.
	if next, ok := stepFontSize("small", -1); ok || next != "small" {
		t.Errorf("step below small: %q, %v", next, ok)
	}
	if next, ok := stepFontSize("small", 1); !ok || next != "" {
		t.Errorf("step small->default: %q, %v", next, ok)
	}
	if next, ok := stepFontSize("", 1); !ok || next != "large" {
		t.Errorf("step default->large: %q, %v", next, ok)
	}
	if next, ok := stepFontSize("large", 1); !ok || next != "extraLarge" {
		t.Errorf("step large->extraLarge: %q, %v", next, ok)
	}
	if next, ok := stepFontSize("extraLarge", 1); ok || next != "extraLarge" {
		t.Errorf("step above extraLarge: %q, %v", next, ok)
	}

	// Plus formats cleanly in shortcut text on every platform.
	wantShortcut := "Ctrl++"
	if runtime.GOOS == "darwin" {
		wantShortcut = "⌘+"
	}
	if got := shortcutText("CmdOrCtrl+Plus"); got != wantShortcut {
		t.Errorf("shortcutText(CmdOrCtrl+Plus) = %q, want %q", got, wantShortcut)
	}
}
