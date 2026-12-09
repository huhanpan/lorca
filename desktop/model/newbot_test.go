package model

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/lorca/desktop/l10n"
)

func TestRandomBotNameAvoidsCollisionsAndFollowsLanguage(t *testing.T) {
	prev := l10n.Chosen()
	t.Cleanup(func() { l10n.Set(string(prev), "en-US") })

	l10n.Set(string(l10n.English), "en-US")
	var existing []*Bot
	for _, name := range randomBotNamesEN[:len(randomBotNamesEN)-1] {
		existing = append(existing, &Bot{Name: name})
	}
	wantLast := randomBotNamesEN[len(randomBotNamesEN)-1]
	if got := RandomBotName(existing); got != wantLast {
		t.Fatalf("with one English name left, got %q, want %q", got, wantLast)
	}

	// Once the pool is exhausted, it appends a number not yet taken.
	existing = append(existing, &Bot{Name: wantLast})
	got := RandomBotName(existing)
	if !strings.HasSuffix(got, " 2") {
		t.Fatalf("exhausted pool gave %q, want suffix ' 2'", got)
	}

	// Chinese language draws from the Chinese pool.
	l10n.Set(string(l10n.Chinese), "zh-CN")
	zhGot := RandomBotName(nil)
	if !slices.Contains(randomBotNamesZH, zhGot) {
		t.Fatalf("Chinese random name %q not in Chinese pool", zhGot)
	}
}

func TestDefaultNewBotAndCreateDefaultBot(t *testing.T) {
	store := NewStore(nil, func(fn func()) { fn() }, true)
	store.Start()

	// DefaultRunner prefers this computer.
	botID, ok := store.CreateDefaultBot("")
	if !ok {
		t.Fatal("CreateDefaultBot returned false with paired Runners")
	}
	bot := store.Bot(botID)
	if bot == nil {
		t.Fatal("created bot missing from store")
	}
	if strings.TrimSpace(bot.Name) == "" {
		t.Error("expected non-empty random name")
	}
	if bot.Description != "" {
		t.Errorf("expected empty description, got %q", bot.Description)
	}
	if !slices.Contains(BotShapes, bot.Shape) || !IsAccent(string(bot.Accent)) {
		t.Errorf("invalid look: shape=%q accent=%q", bot.Shape, bot.Accent)
	}
	if bot.RunnerID != store.DefaultRunner().ID {
		t.Errorf("runner = %q, want %q", bot.RunnerID, store.DefaultRunner().ID)
	}
	if bot.Provider != store.PreferredProvider() {
		t.Errorf("provider = %q, want %q", bot.Provider, store.PreferredProvider())
	}
	if bot.Model != "" || bot.Thinking != "" {
		t.Errorf("expected default model/thinking, got %q / %q", bot.Model, bot.Thinking)
	}

	// Explicit runnerID overrides DefaultRunner when it names a Runner.
	var other *Device
	for _, r := range store.Runners() {
		if r.ID != store.DefaultRunner().ID {
			other = r
			break
		}
	}
	if other != nil {
		id2, ok := store.CreateDefaultBot(other.ID)
		if !ok || store.Bot(id2).RunnerID != other.ID {
			t.Errorf("CreateDefaultBot(%q) runner = %v", other.ID, store.Bot(id2))
		}
	}

	// No Runners paired -> returns false.
	empty := NewStore(nil, func(fn func()) { fn() }, false)
	if _, ok := empty.CreateDefaultBot(""); ok {
		t.Error("CreateDefaultBot succeeded without any Runner")
	}
}
