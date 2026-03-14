/**
 * Service Worker — background script for the extension.
 *
 * Receives captured conversation turns from content scripts,
 * buffers messages per conversation, sends them to the Go backend,
 * and keeps a local log in chrome.storage.local for debugging/history.
 */

import type {
  CapturePayload,
  CaptureMessagePayload,
  ExtensionSettings,
} from "../types/chatgpt";

const DEFAULTS: ExtensionSettings = {
  enabled: true,
  backendUrl: "http://localhost:8080",
};

// Buffer: conversationId -> messages[]
const conversationBuffers = new Map<string, {
  title: string;
  messages: CaptureMessagePayload[];
  flushTimer: ReturnType<typeof setTimeout> | null;
}>();

// Debounce time: wait for conversation to settle before sending
const FLUSH_DELAY_MS = 3000;

// Max local log entries to keep (prevent storage bloat)
const MAX_LOG_ENTRIES = 200;

async function getSettings(): Promise<ExtensionSettings> {
  const result = await chrome.storage.local.get("settings");
  return { ...DEFAULTS, ...(result.settings || {}) };
}

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
  if (message.type === "captured_turn") {
    handleCapturedTurn(message.data);
    sendResponse({ ok: true });
  } else if (message.type === "get_status") {
    getSettings().then((settings) => {
      sendResponse({ enabled: settings.enabled, backendUrl: settings.backendUrl });
    });
    return true;
  } else if (message.type === "set_enabled") {
    chrome.storage.local.get("settings", (result) => {
      const settings = { ...DEFAULTS, ...(result.settings || {}), enabled: message.enabled };
      chrome.storage.local.set({ settings });
      sendResponse({ ok: true });
    });
    return true;
  } else if (message.type === "set_backend_url") {
    chrome.storage.local.get("settings", (result) => {
      const settings = { ...DEFAULTS, ...(result.settings || {}), backendUrl: message.url };
      chrome.storage.local.set({ settings });
      sendResponse({ ok: true });
    });
    return true;
  } else if (message.type === "get_capture_log") {
    chrome.storage.local.get("captureLog", (result) => {
      sendResponse({ log: result.captureLog || [] });
    });
    return true;
  } else if (message.type === "clear_capture_log") {
    chrome.storage.local.set({ captureLog: [] });
    sendResponse({ ok: true });
  }
});

async function handleCapturedTurn(data: any): Promise<void> {
  const settings = await getSettings();
  if (!settings.enabled) return;

  const { conversationId, title, userMessage, assistantMessage } = data;
  if (!conversationId) return;

  // Get or create buffer for this conversation
  let buffer = conversationBuffers.get(conversationId);
  if (!buffer) {
    buffer = { title: title || "New chat", messages: [], flushTimer: null };
    conversationBuffers.set(conversationId, buffer);
  }

  // Update title if it changed
  if (title && title !== "New chat") {
    buffer.title = title;
  }

  // Add messages (avoid duplicates by checking id)
  const existingIds = new Set(buffer.messages.map((m) => m.id));

  if (userMessage && !existingIds.has(userMessage.id)) {
    buffer.messages.push({
      id: userMessage.id,
      role: "user",
      content: userMessage.content,
      model: null,
      timestamp: userMessage.timestamp,
    });
  }

  if (assistantMessage && !existingIds.has(assistantMessage.id)) {
    buffer.messages.push({
      id: assistantMessage.id,
      role: "assistant",
      content: assistantMessage.content,
      model: assistantMessage.model,
      timestamp: assistantMessage.timestamp,
    });
  }

  // Reset flush timer (debounce)
  if (buffer.flushTimer) {
    clearTimeout(buffer.flushTimer);
  }

  buffer.flushTimer = setTimeout(() => {
    flushConversation(conversationId);
  }, FLUSH_DELAY_MS);
}

async function flushConversation(conversationId: string): Promise<void> {
  const buffer = conversationBuffers.get(conversationId);
  if (!buffer || buffer.messages.length === 0) return;

  const settings = await getSettings();

  const payload: CapturePayload = {
    platform: "chatgpt",
    conversation_id: conversationId,
    title: buffer.title,
    messages: [...buffer.messages].sort((a, b) => a.timestamp - b.timestamp),
  };

  // Save to local log regardless of backend success
  await saveToLocalLog(payload);

  // Send to backend
  let backendSuccess = false;
  try {
    const response = await fetch(`${settings.backendUrl}/api/capture`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    if (response.ok) {
      backendSuccess = true;
      console.log(
        `[LLM Capture] Sent ${payload.messages.length} messages for conversation ${conversationId}`
      );
    } else {
      console.error(
        `[LLM Capture] Backend returned ${response.status}:`,
        await response.text()
      );
    }
  } catch (err) {
    console.error("[LLM Capture] Failed to send to backend:", err);
  }

  // Clear buffer after local log is saved (even if backend failed)
  conversationBuffers.delete(conversationId);

  // Update the log entry with backend status
  await updateLogEntryStatus(conversationId, payload.messages[0]?.timestamp, backendSuccess);
}

/**
 * Save a capture payload to chrome.storage.local as a log entry.
 * Keeps up to MAX_LOG_ENTRIES most recent entries.
 */
async function saveToLocalLog(payload: CapturePayload): Promise<void> {
  try {
    const result = await chrome.storage.local.get("captureLog");
    const log: CaptureLogEntry[] = result.captureLog || [];

    const entry: CaptureLogEntry = {
      timestamp: Date.now(),
      conversationId: payload.conversation_id,
      title: payload.title,
      platform: payload.platform,
      messageCount: payload.messages.length,
      messages: payload.messages.map((m) => ({
        role: m.role,
        contentPreview: m.content.slice(0, 100) + (m.content.length > 100 ? "..." : ""),
        model: m.model,
        timestamp: m.timestamp,
      })),
      backendSent: false, // Will be updated after backend call
    };

    log.push(entry);

    // Trim to max entries
    while (log.length > MAX_LOG_ENTRIES) {
      log.shift();
    }

    await chrome.storage.local.set({ captureLog: log });
    console.log(`[LLM Capture] Saved to local log (${log.length} entries)`);
  } catch (err) {
    console.error("[LLM Capture] Failed to save local log:", err);
  }
}

/**
 * Update the most recent log entry for a conversation with backend send status.
 */
async function updateLogEntryStatus(
  conversationId: string,
  firstMsgTimestamp: number | undefined,
  backendSuccess: boolean
): Promise<void> {
  try {
    const result = await chrome.storage.local.get("captureLog");
    const log: CaptureLogEntry[] = result.captureLog || [];

    // Find the most recent entry for this conversation
    for (let i = log.length - 1; i >= 0; i--) {
      if (log[i].conversationId === conversationId) {
        log[i].backendSent = backendSuccess;
        break;
      }
    }

    await chrome.storage.local.set({ captureLog: log });
  } catch {}
}

interface CaptureLogEntry {
  timestamp: number;
  conversationId: string;
  title: string;
  platform: string;
  messageCount: number;
  messages: {
    role: string;
    contentPreview: string;
    model: string | null;
    timestamp: number;
  }[];
  backendSent: boolean;
}
