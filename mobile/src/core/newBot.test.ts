import { describe, expect, test } from "bun:test";
import { BOT_SHAPES } from "../ui/characters";
import { defaultNewBot, RANDOM_BOT_NAMES_EN, RANDOM_BOT_NAMES_ZH, randomBotName } from "./newBot";
import type { Bot, Device, ProviderStatus } from "./model";

const mac: Device = { id: "dev-mac", name: "Mac", os: "macos", os_version: "15", model: "MacBook Pro", created_at: 0, last_seen: 0 };
const linux: Device = { id: "dev-linux", name: "Studio", os: "linux", os_version: "6", model: "Linux", created_at: 0, last_seen: 0 };
const iphone: Device = { id: "dev-phone", name: "iPhone", os: "ios", os_version: "18", model: "iPhone", created_at: 0, last_seen: 0 };

describe("defaultNewBot", () => {
  test("randomBotName avoids existing names, numbers once full, and follows language", () => {
    const almostAll = RANDOM_BOT_NAMES_EN.slice(0, -1).map((name) => ({ name }));
    const last = RANDOM_BOT_NAMES_EN[RANDOM_BOT_NAMES_EN.length - 1];
    expect(randomBotName(almostAll, "en", () => 0)).toBe(last);

    const all = RANDOM_BOT_NAMES_EN.map((name) => ({ name }));
    expect(randomBotName(all, "en", () => 0)).toBe(`${RANDOM_BOT_NAMES_EN[0]} 2`);

    const zhName = randomBotName([], "zh", () => 0);
    expect(RANDOM_BOT_NAMES_ZH).toContain(zhName);
  });

  test("picks an online Runner, preferred provider, random name, and default empty description", () => {
    const providers: ProviderStatus[] = [
      { kind: "deepseek", is_connected: false },
      { kind: "anthropic", is_connected: true },
    ];
    const existing: Bot[] = [
      { id: "b1", name: "Chef", description: "", shape: "blob", accent: "indigo", runner_id: "dev-mac", provider: "anthropic", created_at: 0 },
    ];
    const draft = defaultNewBot([iphone, mac, linux], existing, providers, (id) => id === "dev-linux", "en", () => 0);
    expect(draft).toBeDefined();
    expect(draft!.runner_id).toBe("dev-linux");
    expect(draft!.provider).toBe("anthropic");
    expect(draft!.description).toBe("");
    expect(RANDOM_BOT_NAMES_EN).toContain(draft!.name);
    expect(BOT_SHAPES).toContain(draft!.shape);
    expect(draft!.shape).not.toBe("blob");
    expect(draft!.accent).not.toBe("indigo");
  });

  test("returns undefined when no Runner is paired", () => {
    expect(defaultNewBot([iphone], [], [], () => true, "en")).toBeUndefined();
  });
});
