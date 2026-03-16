import type { RawCaptureRequest } from "../types/capture";

const enabledCheckbox = document.getElementById("enabled") as HTMLInputElement;
const backendUrlInput = document.getElementById("backendUrl") as HTMLInputElement;
const statusDiv = document.getElementById("status") as HTMLDivElement;
const dashboardLink = document.getElementById("dashboardLink") as HTMLAnchorElement;
const logEntriesDiv = document.getElementById("logEntries") as HTMLDivElement;
const clearLogBtn = document.getElementById("clearLog") as HTMLButtonElement;
const retryFailedBtn = document.getElementById("retryFailed") as HTMLButtonElement;
const pendingCount = document.getElementById("pendingCount") as HTMLSpanElement;
const failedCount = document.getElementById("failedCount") as HTMLSpanElement;
const sentCount = document.getElementById("sentCount") as HTMLSpanElement;

chrome.runtime.sendMessage({ type: "get_status" }, (response) => {
  if (response) {
    enabledCheckbox.checked = response.enabled;
    backendUrlInput.value = response.backendUrl || "http://localhost:8080";
    dashboardLink.href = (response.backendUrl || "http://localhost:8080").replace(":8080", ":5173");
    checkBackendStatus(response.backendUrl || "http://localhost:8080");
  }
});

loadCaptureLog();
window.setInterval(() => {
  loadCaptureLog();
  checkBackendStatus(backendUrlInput.value.trim() || "http://localhost:8080");
}, 2000);

enabledCheckbox.addEventListener("change", () => {
  chrome.runtime.sendMessage({
    type: "set_enabled",
    enabled: enabledCheckbox.checked,
  });
});

let urlTimer: ReturnType<typeof setTimeout>;
backendUrlInput.addEventListener("input", () => {
  clearTimeout(urlTimer);
  urlTimer = setTimeout(() => {
    const url = backendUrlInput.value.trim();
    if (url) {
      chrome.runtime.sendMessage({ type: "set_backend_url", url }, () => {
        loadCaptureLog();
      });
      checkBackendStatus(url);
    }
  }, 500);
});

clearLogBtn.addEventListener("click", () => {
  chrome.runtime.sendMessage({ type: "clear_capture_log" }, () => {
    loadCaptureLog();
  });
});

retryFailedBtn.addEventListener("click", () => {
  chrome.runtime.sendMessage({ type: "retry_failed" }, () => {
    loadCaptureLog();
  });
});

async function checkBackendStatus(backendUrl: string): Promise<void> {
  statusDiv.textContent = "Checking...";
  statusDiv.className = "status checking";

  try {
    const response = await fetch(`${backendUrl}/api/health`, {
      signal: AbortSignal.timeout(3000),
    });
    if (response.ok) {
      statusDiv.textContent = "Backend connected";
      statusDiv.className = "status connected";
    } else {
      statusDiv.textContent = `Backend error: ${response.status}`;
      statusDiv.className = "status disconnected";
    }
  } catch {
    statusDiv.textContent = "Backend not reachable";
    statusDiv.className = "status disconnected";
  }
}

function loadCaptureLog(): void {
  chrome.runtime.sendMessage({ type: "get_delivery_state" }, (state) => {
    pendingCount.textContent = String(state?.summary?.pending || 0);
    failedCount.textContent = String(state?.summary?.failed || 0);
    sentCount.textContent = String(state?.summary?.sent || 0);
  });

  chrome.runtime.sendMessage({ type: "get_capture_log" }, (response) => {
    if (!response?.log || response.log.length === 0) {
      logEntriesDiv.innerHTML = '<div class="log-empty">No captures yet</div>';
      return;
    }

    const entries = response.log.slice(0, 20);
    logEntriesDiv.innerHTML = entries
      .map((entry: any) => {
        const time = new Date(entry.updatedAt || entry.createdAt).toLocaleTimeString();
        const date = new Date(entry.updatedAt || entry.createdAt).toLocaleDateString();
        const previews = getMessagePreviews(entry.payload);
        const errorLine = entry.lastError
          ? `<div class="log-error">${escapeHtml(entry.lastError)}</div>`
          : "";

        return `
          <div class="log-entry">
            <div class="log-entry-header">
              <span class="log-time">${date} ${time}</span>
              <span class="log-status ${entry.status}">${escapeHtml(entry.status)}</span>
            </div>
            <div class="log-entry-title">${escapeHtml(entry.title)}</div>
            <div class="log-meta">${escapeHtml(entry.platform)} | ${escapeHtml(entry.source)} | attempts ${entry.attempts}</div>
            <div class="log-messages">${previews}</div>
            ${errorLine}
          </div>
        `;
      })
      .join("");
  });
}

function getMessagePreviews(payload: RawCaptureRequest): string {
  const domMessages = payload?.dom_snapshot?.messages;
  if (Array.isArray(domMessages)) {
    return domMessages
      .slice(-4)
      .map((message: any) => {
        const icon = message.role === "user" ? "U" : "A";
        return `<div class="log-msg"><span class="log-role">${icon}</span> ${escapeHtml(previewText(message.content || ""))}</div>`;
      })
      .join("");
  }

  const userPreview = extractUserPreview(payload.request_body || "");
  const assistantPreview = extractAssistantPreview(payload.response_body || "");
  if (userPreview || assistantPreview) {
    return [
      userPreview
        ? `<div class="log-msg"><span class="log-role">U</span> ${escapeHtml(previewText(userPreview))}</div>`
        : "",
      assistantPreview
        ? `<div class="log-msg"><span class="log-role">A</span> ${escapeHtml(previewText(assistantPreview))}</div>`
        : "",
    ].join("");
  }

  return '<div class="log-empty">No preview available</div>';
}

function extractUserPreview(raw: string): string {
  const parsed = tryParseJSON(raw);
  if (!parsed) return "";
  const text = findFirstString(parsed, ["prompt", "text", "content"]);
  return text || "";
}

function extractAssistantPreview(raw: string): string {
  const parsed = tryParseJSON(raw);
  if (!parsed) return previewText(raw.replace(/^data:\s*/gm, "").trim());
  const text = findFirstString(parsed, ["completion", "output", "text", "content"]);
  return text || "";
}

function tryParseJSON(raw: string): any {
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

function findFirstString(value: any, keys: string[]): string | null {
  if (!value) return null;
  if (typeof value === "string") {
    const trimmed = value.trim();
    return trimmed || null;
  }
  if (Array.isArray(value)) {
    for (const item of value) {
      const match = findFirstString(item, keys);
      if (match) return match;
    }
    return null;
  }
  if (typeof value === "object") {
    for (const key of keys) {
      if (key in value) {
        const match = findFirstString(value[key], keys);
        if (match) return match;
      }
    }
    for (const nested of Object.values(value)) {
      const match = findFirstString(nested, keys);
      if (match) return match;
    }
  }
  return null;
}

function previewText(text: string): string {
  if (text.length <= 100) return text;
  return `${text.slice(0, 100)}...`;
}

function escapeHtml(text: string): string {
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
}
