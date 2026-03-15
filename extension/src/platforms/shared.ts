import type { CaptureMessagePayload, PlatformSlug } from "../types/capture";

const TITLE_SUFFIXES = [
  " - ChatGPT",
  " | ChatGPT",
  " - Claude",
  " | Claude",
  " - Gemini",
  " | Gemini",
];

export function cleanTitle(title: string, fallback = "New chat"): string {
  const trimmed = title.trim();
  if (!trimmed) return fallback;

  for (const suffix of TITLE_SUFFIXES) {
    if (trimmed.endsWith(suffix)) {
      const value = trimmed.slice(0, -suffix.length).trim();
      return value || fallback;
    }
  }

  return trimmed;
}

export function textFromNode(node: Element | null): string {
  return node?.textContent?.replace(/\s+/g, " ").trim() || "";
}

export function stableHash(input: string): string {
  let hash = 0;
  for (let i = 0; i < input.length; i++) {
    hash = (hash << 5) - hash + input.charCodeAt(i);
    hash |= 0;
  }
  return Math.abs(hash).toString(36);
}

export function buildMessageId(
  platform: PlatformSlug,
  role: string,
  index: number,
  content: string
): string {
  return `${platform}-${role}-${index}-${stableHash(content.slice(0, 280))}`;
}

export function normalizeModelName(model: string | null): string | null {
  if (!model) return null;
  const trimmed = model.replace(/\s+/g, " ").trim();
  return trimmed ? trimmed.toLowerCase() : null;
}

export function createSnapshotSignature(
  conversationId: string,
  messages: CaptureMessagePayload[]
): string {
  const tail = messages.slice(-4).map((message) => `${message.id}:${message.role}:${message.content.slice(0, 40)}`);
  return `${conversationId}:${messages.length}:${stableHash(tail.join("|"))}`;
}

export function toTimestampSeconds(timestamp: number | null | undefined): number {
  if (!timestamp || Number.isNaN(timestamp)) {
    return Math.floor(Date.now() / 1000);
  }
  return timestamp > 1e12 ? Math.floor(timestamp / 1000) : Math.floor(timestamp);
}
