package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A drag runs across a message's paragraphs, list, and code, and Copy joins them a line apart,
// without the list's markers.
func TestMessageSelectsAcrossBlocks(t *testing.T) {
	text := "First paragraph.\n\nSecond paragraph.\n\n- one\n- two\n\n```\ncode line\n```"
	tt := ui.NewTester(func(c *ui.Context) {
		applyTheme(c)
		ui.Column(c).Padding(20).Width(360).Children(func() { markdownView(c, text, markdownOptions{}) })
	}, 400, 400)
	first, ok := tt.Find("First paragraph.")
	if !ok {
		t.Fatalf("no first paragraph: %q", tt.Texts())
	}
	last, ok := tt.Find("code line")
	if !ok {
		t.Fatalf("no code: %q", tt.Texts())
	}
	tt.Press(first.X+1, first.Y+first.H/2)
	tt.Move(last.X+last.W/2, last.Y+last.H/2)
	tt.Release(last.X+last.W-1, last.Y+last.H/2)
	tt.Key(ui.Cmd, ui.KeyC)
	want := "First paragraph.\nSecond paragraph.\none\ntwo\ncode line"
	if got := tt.Clipboard(); got != want {
		t.Errorf("copied %q, want %q", got, want)
	}
}

// A right-click on a message's text offers Reply above Copy and Select All, and Delete Message
// below: Reply starts a reply to it, and the others act on its text or remove it.
func TestMessageTextMenu(t *testing.T) {
	m := demoWindow(t)
	tt := ui.NewTester(m.frame(m.view), 1000, 700)
	runPosts()
	// The transcript settles at its end over its first frames.
	for range 5 {
		tt.Frame()
	}
	time.Sleep(300 * time.Millisecond)
	tt.Frame()
	bubble, ok := tt.Find("Great. Keep the announcement as a draft until I've reviewed it.")
	if !ok {
		t.Fatalf("no message: %q", tt.Texts())
	}
	tt.RightClickAt(bubble.X+40, bubble.Y+20)
	if want := []string{L("Reply"), L("Save as Standing Instruction…"), "-", "Copy", "-", "Select All", "-", L("Delete Message")}; !slices.Equal(tt.Menu(), want) {
		t.Fatalf("menu %q, want %q", tt.Menu(), want)
	}
	if err := tt.ChooseMenuItem(L("Reply")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if m.chat.composer.reply == nil {
		t.Error("Reply started no reply")
	}
	// Select All and Copy from the same menu take the message's text. The reply's bar moved it.
	for _, item := range []string{"Select All", "Copy"} {
		for range 3 {
			tt.Frame()
		}
		bubble, _ = tt.Find("Great. Keep the announcement as a draft until I've reviewed it.")
		tt.RightClickAt(bubble.X+40, bubble.Y+20)
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if got := tt.Clipboard(); got != "Great. Keep the announcement as a draft until I've reviewed it." {
		t.Errorf("copied %q", got)
	}
}

// Delete Message confirms before removing one message (clearing any reply to it), and Clear Chat
// confirms before emptying the whole chat while keeping it in the sidebar.
func TestDeleteMessageAndClearChat(t *testing.T) {
	m := demoWindow(t)
	store.Subscribe(m.storeChanged)
	tt := ui.NewTester(m.frame(m.view), 1000, 700)
	runPosts()
	for range 5 {
		tt.Frame()
	}
	time.Sleep(300 * time.Millisecond)
	tt.Frame()

	chatID := m.chat.chatID
	before := len(store.Chat(chatID).Messages)
	if before < 2 {
		t.Fatalf("want at least 2 messages in demo chat, got %d", before)
	}

	// Start a reply to the target message, then delete it from its context menu.
	const targetText = "Great. Keep the announcement as a draft until I've reviewed it."
	bubble, ok := tt.Find(targetText)
	if !ok {
		t.Fatalf("no message: %q", tt.Texts())
	}
	tt.RightClickAt(bubble.X+40, bubble.Y+20)
	if err := tt.ChooseMenuItem(L("Reply")); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		tt.Frame()
	}
	if m.chat.composer.reply == nil {
		t.Fatal("expected active reply before delete")
	}
	bubble, ok = tt.Find(targetText)
	if !ok {
		t.Fatalf("message disappeared before delete: %q", tt.Texts())
	}
	tt.RightClickAt(bubble.X+40, bubble.Y+20)
	if err := tt.ChooseMenuItem(L("Delete Message")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(L("Delete this message?")) {
		t.Fatalf("no delete confirmation: %q", tt.Texts())
	}
	if err := tt.Click(L("Delete")); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		tt.Frame()
	}
	if got := len(store.Chat(chatID).Messages); got != before-1 {
		t.Fatalf("message count %d, want %d", got, before-1)
	}
	if m.chat.composer.reply != nil {
		t.Error("reply target was not cleared after deleting the message")
	}

	// Clear Chat asks first, then empties the chat without removing it from the store.
	title := store.Title(store.Chat(chatID))
	m.run("clearChat")
	tt.Frame()
	if !tt.HasText(L("Clear “%@”?", title)) {
		t.Fatalf("no clear confirmation: %q", tt.Texts())
	}
	if err := tt.Click(L("Clear Chat")); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		tt.Frame()
	}
	chat := store.Chat(chatID)
	if chat == nil {
		t.Fatal("chat removed instead of cleared")
	}
	if len(chat.Messages) != 0 {
		t.Fatalf("cleared chat still has %d messages", len(chat.Messages))
	}
}
