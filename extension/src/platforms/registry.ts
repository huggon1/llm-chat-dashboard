import type { PlatformAdapter } from "./types";
import { chatgptAdapter } from "./chatgpt";
import { claudeAdapter } from "./claude";
import { geminiAdapter } from "./gemini";

export const platformAdapters: PlatformAdapter[] = [
  chatgptAdapter,
  claudeAdapter,
  geminiAdapter,
];

export function getPlatformAdapter(location: Location): PlatformAdapter | null {
  return platformAdapters.find((adapter) => adapter.match(location)) || null;
}
