import type {
  DeliveryQueueEntry,
  ExtensionSettings,
  RawCaptureEvent,
  RawCaptureRequest,
} from "../types/capture";
import { stableHash } from "../platforms/shared";

const DEFAULTS: ExtensionSettings = {
  enabled: true,
  backendUrl: "http://localhost:8080",
};

const QUEUE_STORAGE_KEY = "deliveryQueue";
const MAX_LOG_ENTRIES = 200;
const RETRY_BASE_DELAY_MS = 5_000;
const RETRY_MAX_DELAY_MS = 60_000;

let isProcessingQueue = false;

chrome.runtime.onInstalled.addListener(() => {
  chrome.alarms.create("llm-capture-retry", { periodInMinutes: 1 });
  void processQueue();
});

chrome.runtime.onStartup.addListener(() => {
  void processQueue();
});

chrome.alarms.onAlarm.addListener((alarm) => {
  if (alarm.name === "llm-capture-retry") {
    void processQueue();
  }
});

async function getSettings(): Promise<ExtensionSettings> {
  const result = await chrome.storage.local.get("settings");
  return { ...DEFAULTS, ...(result.settings || {}) };
}

async function getQueue(): Promise<DeliveryQueueEntry[]> {
  const result = await chrome.storage.local.get(QUEUE_STORAGE_KEY);
  return result[QUEUE_STORAGE_KEY] || [];
}

async function setQueue(entries: DeliveryQueueEntry[]): Promise<void> {
  await chrome.storage.local.set({
    [QUEUE_STORAGE_KEY]: entries
      .sort((a, b) => b.updatedAt - a.updatedAt)
      .slice(0, MAX_LOG_ENTRIES),
  });
}

function buildQueueId(payload: RawCaptureRequest): string {
  return `${payload.platform}:${payload.source}:${payload.conversation_id || payload.page_url}:${payload.content_hash || "nohash"}`;
}

function nextRetryDelay(attempts: number): number {
  return Math.min(RETRY_MAX_DELAY_MS, RETRY_BASE_DELAY_MS * Math.max(1, 2 ** Math.max(0, attempts - 1)));
}

function summariseError(status: number | null, body: string | null, err: unknown): string {
  if (status) {
    return `HTTP ${status}${body ? `: ${body.slice(0, 160)}` : ""}`;
  }
  if (err instanceof Error) return err.message;
  return "Unknown delivery error";
}

function toRequest(event: RawCaptureEvent): RawCaptureRequest {
  const contentHash =
    event.contentHash ||
    stableHash(
      JSON.stringify({
        platform: event.platform,
        source: event.source,
        conversationId: event.conversationId || "",
        pageUrl: event.pageUrl,
        network: event.network,
        domSnapshot: event.domSnapshot,
      })
    );

  return {
    platform: event.platform,
    source: event.source,
    conversation_id: event.conversationId || "",
    title: event.title,
    page_url: event.pageUrl,
    captured_at: event.capturedAt,
    request_url: event.network?.requestUrl || "",
    method: event.network?.method || "",
    status: event.network?.status || 0,
    request_body: event.network?.requestBody || "",
    response_body: event.network?.responseBody || "",
    content_type: event.network?.contentType || "",
    content_hash: contentHash,
    dom_snapshot: event.domSnapshot,
  };
}

async function upsertQueueEntry(event: RawCaptureEvent): Promise<void> {
  const payload = toRequest(event);
  const queue = await getQueue();
  const id = buildQueueId(payload);
  const now = Date.now();
  const existing = queue.find((entry) => entry.id === id);

  const nextEntry: DeliveryQueueEntry = existing
    ? {
        ...existing,
        payload,
        title: payload.title,
        updatedAt: now,
        status: existing.status === "sent" ? "pending" : existing.status,
      }
    : {
        id,
        platform: payload.platform,
        source: payload.source,
        conversationId: payload.conversation_id,
        title: payload.title,
        payload,
        status: "pending",
        attempts: 0,
        createdAt: now,
        updatedAt: now,
        lastAttemptAt: null,
        lastError: null,
      };

  const nextQueue = queue.filter((entry) => entry.id !== id);
  nextQueue.unshift(nextEntry);
  await setQueue(nextQueue);
}

async function updateQueueEntry(
  id: string,
  updater: (entry: DeliveryQueueEntry) => DeliveryQueueEntry
): Promise<void> {
  const queue = await getQueue();
  await setQueue(queue.map((entry) => (entry.id === id ? updater(entry) : entry)));
}

async function clearDeliveredEntries(): Promise<void> {
  const queue = await getQueue();
  await setQueue(queue.filter((entry) => entry.status !== "sent"));
}

async function getDeliveryState() {
  const queue = await getQueue();
  return {
    summary: {
      pending: queue.filter((entry) => entry.status === "pending").length,
      sending: queue.filter((entry) => entry.status === "sending").length,
      failed: queue.filter((entry) => entry.status === "failed").length,
      sent: queue.filter((entry) => entry.status === "sent").length,
    },
    entries: queue.slice(0, MAX_LOG_ENTRIES),
  };
}

async function sendPayload(
  payload: RawCaptureRequest
): Promise<{ ok: boolean; status: number | null; body: string | null; error: unknown }> {
  const settings = await getSettings();

  try {
    const response = await fetch(`${settings.backendUrl}/api/capture/raw`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    if (response.ok) {
      return { ok: true, status: response.status, body: null, error: null };
    }

    return {
      ok: false,
      status: response.status,
      body: await response.text(),
      error: null,
    };
  } catch (error) {
    return { ok: false, status: null, body: null, error };
  }
}

async function processQueue(forceFailed = false): Promise<void> {
  if (isProcessingQueue) return;
  isProcessingQueue = true;

  try {
    const queue = await getQueue();
    const now = Date.now();
    const deliverable = queue
      .filter((entry) => {
        if (entry.status === "sent" || entry.status === "sending") return false;
        if (entry.status === "pending") return true;
        if (entry.status === "failed" && forceFailed) return true;
        if (entry.status === "failed" && entry.lastAttemptAt) {
          return now - entry.lastAttemptAt >= nextRetryDelay(entry.attempts);
        }
        return entry.status === "failed";
      })
      .sort((a, b) => a.createdAt - b.createdAt);

    for (const entry of deliverable) {
      await updateQueueEntry(entry.id, (current) => ({
        ...current,
        status: "sending",
        attempts: current.attempts + 1,
        updatedAt: Date.now(),
        lastAttemptAt: Date.now(),
        lastError: null,
      }));

      const result = await sendPayload(entry.payload);
      if (result.ok) {
        await updateQueueEntry(entry.id, (current) => ({
          ...current,
          status: "sent",
          updatedAt: Date.now(),
          lastError: null,
        }));
      } else {
        const lastError = summariseError(result.status, result.body, result.error);
        await updateQueueEntry(entry.id, (current) => ({
          ...current,
          status: "failed",
          updatedAt: Date.now(),
          lastError,
        }));
      }
    }
  } finally {
    isProcessingQueue = false;
  }
}

chrome.runtime.onMessage.addListener((message, _sender, sendResponse) => {
  if (message.type === "raw_capture") {
    void handleRawCapture(message.data).then(() => sendResponse({ ok: true }));
    return true;
  }

  if (message.type === "get_status") {
    getSettings().then((settings) => {
      sendResponse({ enabled: settings.enabled, backendUrl: settings.backendUrl });
    });
    return true;
  }

  if (message.type === "set_enabled") {
    chrome.storage.local.get("settings", (result) => {
      const settings = { ...DEFAULTS, ...(result.settings || {}), enabled: message.enabled };
      chrome.storage.local.set({ settings });
      sendResponse({ ok: true });
    });
    return true;
  }

  if (message.type === "set_backend_url") {
    chrome.storage.local.get("settings", (result) => {
      const settings = { ...DEFAULTS, ...(result.settings || {}), backendUrl: message.url };
      chrome.storage.local.set({ settings });
      void processQueue(true);
      sendResponse({ ok: true });
    });
    return true;
  }

  if (message.type === "get_capture_log") {
    getDeliveryState().then((state) => sendResponse({ log: state.entries }));
    return true;
  }

  if (message.type === "clear_capture_log") {
    clearDeliveredEntries().then(() => sendResponse({ ok: true }));
    return true;
  }

  if (message.type === "get_delivery_state") {
    getDeliveryState().then((state) => sendResponse(state));
    return true;
  }

  if (message.type === "retry_failed") {
    processQueue(true).then(() => sendResponse({ ok: true }));
    return true;
  }

  return false;
});

async function handleRawCapture(data?: RawCaptureEvent): Promise<void> {
  const settings = await getSettings();
  if (!settings.enabled || !data) return;

  await upsertQueueEntry(data);
  await processQueue();
}
