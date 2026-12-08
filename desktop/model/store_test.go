package model

import (
	"encoding/json"
	"testing"
	"time"
)

// What the store sends the CLI for a change, through a transport that records each call.

type recordedCall struct {
	method string
	params string
}

type recordingTransport struct{ calls chan recordedCall }

func (r recordingTransport) Request(method string, params any) (json.RawMessage, error) {
	data, _ := json.Marshal(params)
	r.calls <- recordedCall{method, string(data)}
	return json.RawMessage("{}"), nil
}

func (recordingTransport) Reconnect() {}

func (r recordingTransport) next(t *testing.T) recordedCall {
	t.Helper()
	select {
	case call := <-r.calls:
		return call
	case <-time.After(2 * time.Second):
		t.Fatal("no call")
		return recordedCall{}
	}
}

// A review model is a patch of one provider's, and the provider and the switch leave the models
// out, so no change resets another's.
func TestReviewModelsAreSentAsAPatch(t *testing.T) {
	transport := recordingTransport{calls: make(chan recordedCall, 8)}
	s := NewStore(transport, func(fn func()) { fn() }, false)
	s.AutoReview = AutoReview{IsEnabled: true, Provider: "anthropic", Models: map[ProviderKind]string{"anthropic": "claude-opus-5"}}

	s.SetReviewModel("jev-1.13", "custom:typesafe")
	expect(t, transport.next(t), recordedCall{"auto_review.set", `{"models":{"custom:typesafe":"jev-1.13"}}`})
	expect(t, s.AutoReview.Models, map[ProviderKind]string{"anthropic": "claude-opus-5", "custom:typesafe": "jev-1.13"})

	s.SetReviewModel("", "anthropic")
	expect(t, transport.next(t), recordedCall{"auto_review.set", `{"models":{"anthropic":null}}`})
	expect(t, s.AutoReview.Models, map[ProviderKind]string{"custom:typesafe": "jev-1.13"})

	s.SetReviewProvider("")
	expect(t, transport.next(t), recordedCall{"auto_review.set", `{"provider":null}`})
	s.SetReviewProvider("custom:typesafe")
	expect(t, transport.next(t), recordedCall{"auto_review.set", `{"provider":"custom:typesafe"}`})

	next := s.AutoReview
	next.IsEnabled = false
	s.SetAutoReview(next)
	expect(t, transport.next(t), recordedCall{"auto_review.set", `{"is_enabled":false,"rules":[]}`})
	expect(t, []any{s.AutoReview.Provider, s.AutoReview.Models["custom:typesafe"]}, []any{"custom:typesafe", "jev-1.13"})
}

func TestClearChatAndDeleteMessage(t *testing.T) {
	transport := recordingTransport{calls: make(chan recordedCall, 16)}
	s := NewStore(transport, func(fn func()) { fn() }, false)
	s.isBootstrapping = false
	nextCall := func(method string) recordedCall {
		t.Helper()
		for {
			call := transport.next(t)
			if call.method == "coding.list" {
				continue
			}
			return call
		}
	}
	chat := &Chat{
		ID:          "chat-1",
		Kind:        ChatDM,
		HasMore:     true,
		UnreadCount: 3,
		Usage: &ChatUsage{
			InputTokens:      1200,
			OutputTokens:     400,
			Turns:            4,
			CostUSD:          0.05,
			ContextTokens:    900,
			ContextEstimated: true,
		},
		Messages: []*Message{
			{ID: "m1", Author: You, Body: Body{Kind: BodyText, Text: "one"}, State: MessageState{Kind: StateComplete}},
			{ID: "m2", Author: BotAuthor("b1"), Body: Body{Kind: BodyText, Text: "two"}, State: MessageState{Kind: StateStreaming}},
			{ID: "m3", Author: You, Body: Body{Kind: BodyText, Text: "three"}, State: MessageState{Kind: StateComplete}},
		},
	}
	s.Chats = []*Chat{chat}

	var events []Event
	s.Subscribe(func(e Event) { events = append(events, e) })

	// Streaming messages cannot be deleted individually.
	s.DeleteMessage("chat-1", "m2")
	expect(t, len(chat.Messages), 3)

	// Deleting a completed message updates local state and sends chats.delete_message.
	s.DeleteMessage("chat-1", "m1")
	expect(t, nextCall("chats.delete_message"), recordedCall{"chats.delete_message", `{"chat_id":"chat-1","message_id":"m1"}`})
	expect(t, len(chat.Messages), 2)
	expect(t, chat.Message("m1") == nil, true)

	// Clearing a chat removes messages, clears HasMore/unread/context, preserves cumulative totals, and sends chats.clear.
	s.ClearChat("chat-1")
	expect(t, nextCall("chats.clear"), recordedCall{"chats.clear", `{"chat_id":"chat-1"}`})
	expect(t, len(chat.Messages), 0)
	expect(t, chat.HasMore, false)
	expect(t, chat.UnreadCount, 0)
	expect(t, chat.Usage.ContextTokens, 0)
	expect(t, chat.Usage.ContextEstimated, false)
	expect(t, chat.Usage.Turns, 4)

	// A remote chat.cleared event clears local messages too.
	chat.Messages = []*Message{
		{ID: "m4", Author: You, Body: Body{Kind: BodyText, Text: "four"}, State: MessageState{Kind: StateComplete}},
	}
	chat.HasMore = true
	chat.UnreadCount = 1
	events = nil
	s.HandleEvent("chat.cleared", json.RawMessage(`{"chat_id":"chat-1"}`))
	expect(t, len(chat.Messages), 0)
	expect(t, chat.HasMore, false)
	expect(t, chat.UnreadCount, 0)
	var sawCleared bool
	for _, e := range events {
		if e.Kind == EventChatCleared && e.ChatID == "chat-1" {
			sawCleared = true
		}
	}
	expect(t, sawCleared, true)
}

func TestConnectedProviderKinds(t *testing.T) {
	s := NewStore(nil, func(fn func()) { fn() }, false)
	s.Providers = []ProviderCredential{
		{Kind: "deepseek", IsConnected: false},
		{Kind: "anthropic", IsConnected: true},
		{Kind: "gemini", IsConnected: false},
		{Kind: "chatgpt", IsConnected: true},
		{Kind: "custom:ollama", IsConnected: true, API: APIChatCompletions},
		{Kind: "custom:openrouter-decisions", IsConnected: true, API: APISystemOne},
	}
	expect(t, s.ConnectedProviderKinds(), []ProviderKind{"anthropic", "chatgpt", "custom:ollama"})
	expect(t, s.PreferredProvider(), "anthropic")

	s.Providers = []ProviderCredential{
		{Kind: "deepseek", IsConnected: false},
		{Kind: "custom:openrouter-decisions", IsConnected: true, API: APISystemOne},
	}
	expect(t, len(s.ConnectedProviderKinds()), 0)
	expect(t, s.PreferredProvider(), "deepseek")
}
