import type { DOMSnapshotPayload, RawCaptureEvent } from "../types/capture";
import { getPlatformAdapter } from "../platforms/registry";
import { createSnapshotSignature, stableHash } from "../platforms/shared";

const adapter = getPlatformAdapter(window.location);
let lastSnapshotSignature = "";
let fallbackTimer: number | null = null;
let flushTimer: number | null = null;
let warnedMissingRuntime = false;
const queuedMessages: RawCaptureEvent[] = [];

type ExtensionRuntime = {
  id?: string;
  lastError?: { message?: string };
  sendMessage: (
    message: unknown,
    callback?: (response?: unknown) => void
  ) => void;
};

function getExtensionRuntime(): ExtensionRuntime | null {
  const chromeRuntime =
    typeof chrome !== "undefined" && chrome?.runtime
      ? (chrome.runtime as ExtensionRuntime)
      : null;
  if (chromeRuntime && typeof chromeRuntime.sendMessage === "function") {
    return chromeRuntime;
  }

  const browserRuntime =
    typeof globalThis !== "undefined" && "browser" in globalThis
      ? ((globalThis as { browser?: { runtime?: ExtensionRuntime } }).browser?.runtime ?? null)
      : null;
  if (browserRuntime && typeof browserRuntime.sendMessage === "function") {
    return browserRuntime;
  }

  return null;
}

function scheduleQueuedFlush(): void {
  if (flushTimer !== null) return;
  flushTimer = window.setInterval(() => {
    if (queuedMessages.length === 0) {
      if (flushTimer !== null) {
        window.clearInterval(flushTimer);
        flushTimer = null;
      }
      return;
    }

    const runtime = getExtensionRuntime();
    if (!runtime) return;

    const pending = queuedMessages.splice(0, queuedMessages.length);
    warnedMissingRuntime = false;
    pending.forEach((message) => sendToRuntime(runtime, message));

    if (flushTimer !== null) {
      window.clearInterval(flushTimer);
      flushTimer = null;
    }
  }, 1000);
}

function sendToRuntime(runtime: ExtensionRuntime, message: RawCaptureEvent): void {
  runtime.sendMessage({ type: "raw_capture", data: message }, () => {
    const lastError =
      typeof chrome !== "undefined" && chrome?.runtime?.lastError
        ? chrome.runtime.lastError
        : runtime.lastError;
    if (lastError) {
      console.error("[LLM Capture] SW sendMessage error:", lastError.message || lastError);
      queuedMessages.push(message);
      scheduleQueuedFlush();
    } else {
      console.log("[LLM Capture] SW acknowledged");
    }
  });
}

function forwardToServiceWorker(message: RawCaptureEvent): void {
  const runtime = getExtensionRuntime();
  if (!runtime) {
    queuedMessages.push(message);
    if (!warnedMissingRuntime) {
      warnedMissingRuntime = true;
      console.warn("[LLM Capture] Extension runtime unavailable, queueing capture event");
    }
    scheduleQueuedFlush();
    return;
  }

  sendToRuntime(runtime, message);
}

window.addEventListener("message", (event) => {
  if (event.source !== window) return;
  if (event.data?.type !== "llm_raw_capture") return;
  forwardToServiceWorker(event.data as RawCaptureEvent);
  scheduleFallback(15_000);
});

function emitSnapshot(): void {
  if (!adapter?.extractMessages) return;

  const meta = adapter.extractConversationMeta(document, window.location);
  if (!meta) return;

  const messages = adapter
    .extractMessages(document, window.location)
    .filter((message) => message.content.trim().length > 0)
    .map((message) => ({
      ...message,
      model: adapter.normalizeModel(message.model),
    }));

  if (messages.length < 2) return;

  const signature = createSnapshotSignature(meta.conversationId, messages);
  if (signature === lastSnapshotSignature) return;
  lastSnapshotSignature = signature;

  const payload: DOMSnapshotPayload = { messages };
  forwardToServiceWorker({
    type: "llm_raw_capture",
    platform: adapter.platform,
    source: "dom_fallback",
    conversationId: meta.conversationId || "",
    title: meta.title,
    pageUrl: window.location.href,
    capturedAt: Date.now(),
    contentHash: stableHash(`${adapter.platform}:${signature}`),
    domSnapshot: payload,
  });
}

function scheduleFallback(delayMs: number): void {
  if (!adapter?.extractMessages) return;
  if (fallbackTimer) window.clearTimeout(fallbackTimer);
  fallbackTimer = window.setTimeout(() => emitSnapshot(), delayMs);
}

if (adapter?.extractMessages) {
  const observer = new MutationObserver(() => scheduleFallback(15_000));
  observer.observe(document.documentElement, {
    childList: true,
    subtree: true,
    characterData: true,
  });

  let lastHref = window.location.href;
  window.setInterval(() => {
    if (window.location.href !== lastHref) {
      lastHref = window.location.href;
      lastSnapshotSignature = "";
      scheduleFallback(2_500);
    }
  }, 1000);

  scheduleFallback(2_500);
}

console.log("[LLM Capture] Content script loaded", adapter?.platform || "unsupported");
