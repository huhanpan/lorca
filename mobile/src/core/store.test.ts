import { expect, mock, test } from "bun:test";
import type { Bot, Chat } from "./model";

// The roster keeps what did not change: the screens memoize on these identities.
mock.module("./prefs", () => ({ loadPrefs: () => ({}), savePrefs: () => {}, coreHome: () => "/unused", pathOf: (p: string) => p, wipePrefs: () => {} }));
mock.module("expo-localization", () => ({ getLocales: () => [{ languageCode: "en", languageTag: "en-US" }] }));
const { applyRoster, clearChat, removeMessage, upsertMessage, useStore } = await import("./store");

const bot: Bot = { id: "bot", name: "Chef", accent: "indigo" } as Bot;

function meta(id: string, extra: Partial<Chat> = {}) {
  return { id, kind: "dm" as const, title: id, bot_ids: ["bot"], is_pinned: false, created_at: 0, unread_count: 0, usage: { input_tokens: 1 } as any, ...extra };
}

test("a roster that repeats the store keeps its chats, bots and lists", () => {
  applyRoster({ devices: [], bots: [bot], chats: [meta("a"), meta("b")] });
  const before = useStore.getState();
  applyRoster({ devices: [], bots: [{ ...bot }], chats: [meta("a"), meta("b")] });
  const after = useStore.getState();
  expect(after.chats).toBe(before.chats);
  expect(after.bots).toBe(before.bots);
  expect(after.devices).toBe(before.devices);
});

test("a changed chat is new, the others keep their identity", () => {
  applyRoster({ devices: [], bots: [bot], chats: [meta("a"), meta("b")] });
  const before = useStore.getState().chats;
  applyRoster({ devices: [], bots: [bot], chats: [meta("a"), meta("b", { unread_count: 2 })] });
  const after = useStore.getState().chats;
  expect(after).not.toBe(before);
  expect(after[0]).toBe(before[0]);
  expect(after[1]).not.toBe(before[1]);
  expect(after[1].unread_count).toBe(2);
});

test("removeMessage drops one message and clearChat empties the transcript while keeping the chat", () => {
  applyRoster({
    devices: [],
    bots: [bot],
    chats: [meta("a", { unread_count: 2, has_more: true, usage: { input_tokens: 100, output_tokens: 50, turns: 2, context_tokens: 80, context_estimated: true } as any })],
  });
  upsertMessage({ id: "m1", chat_id: "a", author: { kind: "you" }, body: { kind: "text", text: "first" }, created_at: 1, state: { kind: "complete" } } as any);
  upsertMessage({ id: "m2", chat_id: "a", author: { kind: "you" }, body: { kind: "text", text: "second" }, created_at: 2, state: { kind: "complete" } } as any);

  removeMessage("a", "m1");
  expect(useStore.getState().chats[0].messages.map((m) => m.id)).toEqual(["m2"]);

  clearChat("a");
  const state = useStore.getState();
  expect(state.chats.length).toBe(1);
  expect(state.chats[0].messages).toEqual([]);
  expect(state.chats[0].unread_count).toBe(0);
  expect(state.chats[0].has_more).toBe(false);
  expect(state.chats[0].usage?.context_tokens).toBe(0);
  expect(state.chats[0].usage?.context_estimated).toBe(false);
});
