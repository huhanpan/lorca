import { BOT_SHAPES, type BotShape } from "../ui/characters";
import { connectedProviders, isRunner, PROVIDER_KINDS, type Accent, type Bot, type Device, type ProviderStatus } from "./model";

export interface DefaultBotDraft {
  name: string;
  description: string;
  shape: BotShape;
  accent: Accent;
  runner_id: string;
  provider: string;
}

const ACCENTS: readonly Accent[] = ["indigo", "blue", "teal", "green", "orange", "pink", "purple", "red"];

// Random names drawn when creating a bot immediately with default settings; the user can rename it
// later in Details. Kept in sync with desktop/model/newbot.go.
export const RANDOM_BOT_NAMES_EN: readonly string[] = [
  "Nova", "Scout", "Quill", "Ember", "Patch", "Sage", "Atlas", "Echo",
  "Lumen", "Wren", "Flint", "Clover", "Cedar", "Maple", "Pebble", "Ripple",
  "Spark", "Tide", "Breeze", "Coral", "Drift", "Fern", "Grove", "Hazel",
  "Iris", "Juniper", "Kite", "Lark", "Moss", "Nori", "Opal", "Pine",
  "Reed", "Sable", "Terra", "Vale", "Willow", "Zephyr", "Pip", "Bramble",
];

export const RANDOM_BOT_NAMES_ZH: readonly string[] = [
  "星尘", "微风", "清岚", "青禾", "云岫", "松果", "竹影", "晨露",
  "晴川", "溪月", "琥珀", "琉璃", "拾光", "林涧", "白露", "山岚",
  "飞羽", "星澜", "木棉", "青柠", "珊瑚", "流萤", "小满", "霜降",
  "谷雨", "芒种", "白芷", "苏木", "云杉", "枫眠", "沧澜", "景行",
  "知秋", "明川", "青崖", "星野", "素问", "南风", "临溪", "扶摇",
];

function pick<T>(items: readonly T[], rng: () => number): T {
  const index = Math.min(items.length - 1, Math.floor(rng() * items.length));
  return items[index];
}

/// Picks a random name in the app's language, preferring one not already taken by an existing bot.
/// Once every name in the pool is taken, appends a number ("Nova 2").
export function randomBotName(existing: readonly Pick<Bot, "name">[], lang: "en" | "zh", rng: () => number = Math.random): string {
  const pool = lang === "zh" ? RANDOM_BOT_NAMES_ZH : RANDOM_BOT_NAMES_EN;
  const used = new Set(existing.map((bot) => bot.name.trim().toLowerCase()));
  const available = pool.filter((name) => !used.has(name.toLowerCase()));
  if (available.length > 0) return pick(available, rng);
  const base = pick(pool, rng);
  for (let n = 2; ; n++) {
    const candidate = `${base} ${n}`;
    if (!used.has(candidate.toLowerCase())) return candidate;
  }
}

function randomBotLook(existing: readonly Pick<Bot, "shape" | "accent">[], rng: () => number): { shape: BotShape; accent: Accent } {
  const usedShapes = new Set(existing.map((b) => b.shape).filter(Boolean));
  const usedAccents = new Set(existing.map((b) => b.accent).filter(Boolean));
  const shapes = BOT_SHAPES.filter((s) => !usedShapes.has(s));
  const accents = ACCENTS.filter((a) => !usedAccents.has(a));
  return {
    shape: pick(shapes.length ? shapes : BOT_SHAPES, rng),
    accent: pick(accents.length ? accents : ACCENTS, rng),
  };
}

/// Builds a new bot draft with default settings (first online Runner, preferred connected provider,
/// default model and thinking, empty description), a random unused name, and a random look.
/// Returns undefined when no Runner is paired.
export function defaultNewBot(
  devices: readonly Device[],
  bots: readonly Bot[],
  providers: readonly ProviderStatus[],
  isOnline: (deviceId: string) => boolean,
  lang: "en" | "zh",
  rng: () => number = Math.random,
): DefaultBotDraft | undefined {
  const runners = devices.filter(isRunner);
  const runner = runners.find((r) => isOnline(r.id)) ?? runners[0];
  if (!runner) return undefined;
  const connected = connectedProviders(providers);
  const provider = connected[0] ?? PROVIDER_KINDS[0];
  const { shape, accent } = randomBotLook(bots, rng);
  return {
    name: randomBotName(bots, lang, rng),
    description: "",
    shape,
    accent,
    runner_id: runner.id,
    provider,
  };
}
