package model

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/egoist/lorca/desktop/l10n"
)

// randomBotNamesEN and randomBotNamesZH are the names a newly created bot draws from when made
// directly with defaults; the user can rename it in Bot Settings later.
var randomBotNamesEN = []string{
	"Nova", "Scout", "Quill", "Ember", "Patch", "Sage", "Atlas", "Echo",
	"Lumen", "Wren", "Flint", "Clover", "Cedar", "Maple", "Pebble", "Ripple",
	"Spark", "Tide", "Breeze", "Coral", "Drift", "Fern", "Grove", "Hazel",
	"Iris", "Juniper", "Kite", "Lark", "Moss", "Nori", "Opal", "Pine",
	"Reed", "Sable", "Terra", "Vale", "Willow", "Zephyr", "Pip", "Bramble",
}

var randomBotNamesZH = []string{
	"星尘", "微风", "清岚", "青禾", "云岫", "松果", "竹影", "晨露",
	"晴川", "溪月", "琥珀", "琉璃", "拾光", "林涧", "白露", "山岚",
	"飞羽", "星澜", "木棉", "青柠", "珊瑚", "流萤", "小满", "霜降",
	"谷雨", "芒种", "白芷", "苏木", "云杉", "枫眠", "沧澜", "景行",
	"知秋", "明川", "青崖", "星野", "素问", "南风", "临溪", "扶摇",
}

// RandomBotName picks a random name in the app's language, preferring one not already taken by a
// bot in `existing`. Once every name in the pool is taken, it appends a number ("Nova 2").
func RandomBotName(existing []*Bot) string {
	pool := randomBotNamesEN
	if l10n.IsChinese() {
		pool = randomBotNamesZH
	}
	used := make(map[string]bool, len(existing))
	for _, bot := range existing {
		used[strings.ToLower(strings.TrimSpace(bot.Name))] = true
	}
	available := make([]string, 0, len(pool))
	for _, name := range pool {
		if !used[strings.ToLower(name)] {
			available = append(available, name)
		}
	}
	if len(available) > 0 {
		return available[rand.IntN(len(available))]
	}
	base := pool[rand.IntN(len(pool))]
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s %d", base, n)
		if !used[strings.ToLower(candidate)] {
			return candidate
		}
	}
}

func randomBotLook(existing []*Bot) (string, Accent) {
	usedShapes := make(map[string]bool, len(existing))
	usedAccents := make(map[Accent]bool, len(existing))
	for _, bot := range existing {
		if bot.Shape != "" {
			usedShapes[bot.Shape] = true
		}
		if bot.Accent != "" {
			usedAccents[bot.Accent] = true
		}
	}
	var shapes []string
	for _, s := range BotShapes {
		if !usedShapes[s] {
			shapes = append(shapes, s)
		}
	}
	if len(shapes) == 0 {
		shapes = BotShapes
	}
	var accents []Accent
	for _, a := range Accents {
		if !usedAccents[a] {
			accents = append(accents, a)
		}
	}
	if len(accents) == 0 {
		accents = Accents
	}
	return shapes[rand.IntN(len(shapes))], accents[rand.IntN(len(accents))]
}

// DefaultRunner is the Runner a new bot runs on by default: this computer when it is a Runner,
// else the first online Runner, else the first Runner paired.
func (s *Store) DefaultRunner() *Device {
	runners := s.Runners()
	for _, device := range runners {
		if device.IsThisDevice {
			return device
		}
	}
	for _, device := range runners {
		if device.Status == StatusOnline {
			return device
		}
	}
	if len(runners) > 0 {
		return runners[0]
	}
	return nil
}

// DefaultNewBot builds a NewBot with default settings (preferred provider, default model and
// thinking, empty description), a random unused name, and a random character look. If runnerID
// names a paired Runner, that Runner is used; otherwise DefaultRunner is used.
func (s *Store) DefaultNewBot(runnerID string) (NewBot, bool) {
	var host *Device
	if runnerID != "" {
		if device := s.Device(runnerID); device != nil && device.IsRunner() {
			host = device
		}
	}
	if host == nil {
		host = s.DefaultRunner()
	}
	if host == nil {
		return NewBot{}, false
	}
	shape, accent := randomBotLook(s.Bots)
	return NewBot{
		Name:     RandomBotName(s.Bots),
		Shape:    shape,
		Accent:   accent,
		RunnerID: host.ID,
		Provider: s.PreferredProvider(),
	}, true
}

// CreateDefaultBot creates a bot immediately using default settings and a random name.
// Returns the new bot's id and true, or ("", false) when no Runner is paired.
func (s *Store) CreateDefaultBot(runnerID string) (string, bool) {
	options, ok := s.DefaultNewBot(runnerID)
	if !ok {
		return "", false
	}
	return s.CreateBot(options), true
}
