const enabledCheckbox = document.getElementById("enabled") as HTMLInputElement;
const backendUrlInput = document.getElementById("backendUrl") as HTMLInputElement;
const statusDiv = document.getElementById("status") as HTMLDivElement;
const dashboardLink = document.getElementById("dashboardLink") as HTMLAnchorElement;
const logEntriesDiv = document.getElementById("logEntries") as HTMLDivElement;
const clearLogBtn = document.getElementById("clearLog") as HTMLButtonElement;

// Load current settings
chrome.runtime.sendMessage({ type: "get_status" }, (response) => {
  if (response) {
    enabledCheckbox.checked = response.enabled;
    backendUrlInput.value = response.backendUrl || "http://localhost:8080";
    dashboardLink.href = (response.backendUrl || "http://localhost:8080").replace(":8080", ":5173");
    checkBackendStatus(response.backendUrl || "http://localhost:8080");
  }
});

// Load capture log
loadCaptureLog();

// Toggle enabled
enabledCheckbox.addEventListener("change", () => {
  chrome.runtime.sendMessage({
    type: "set_enabled",
    enabled: enabledCheckbox.checked,
  });
});

// Update backend URL (debounced)
let urlTimer: ReturnType<typeof setTimeout>;
backendUrlInput.addEventListener("input", () => {
  clearTimeout(urlTimer);
  urlTimer = setTimeout(() => {
    const url = backendUrlInput.value.trim();
    if (url) {
      chrome.runtime.sendMessage({ type: "set_backend_url", url });
      checkBackendStatus(url);
    }
  }, 500);
});

// Clear log button
clearLogBtn.addEventListener("click", () => {
  chrome.runtime.sendMessage({ type: "clear_capture_log" }, () => {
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
  chrome.runtime.sendMessage({ type: "get_capture_log" }, (response) => {
    if (!response?.log || response.log.length === 0) {
      logEntriesDiv.innerHTML = '<div class="log-empty">No captures yet</div>';
      return;
    }

    // Show most recent first, limit to 20
    const entries = response.log.slice(-20).reverse();
    logEntriesDiv.innerHTML = entries.map((entry: any) => {
      const time = new Date(entry.timestamp).toLocaleTimeString();
      const date = new Date(entry.timestamp).toLocaleDateString();
      const statusIcon = entry.backendSent ? "✓" : "✗";
      const statusClass = entry.backendSent ? "sent" : "failed";

      const msgPreviews = entry.messages.map((m: any) => {
        const icon = m.role === "user" ? "→" : "←";
        return `<div class="log-msg"><span class="log-role">${icon}</span> ${escapeHtml(m.contentPreview)}</div>`;
      }).join("");

      return `
        <div class="log-entry">
          <div class="log-entry-header">
            <span class="log-time">${date} ${time}</span>
            <span class="log-status ${statusClass}">${statusIcon} ${entry.backendSent ? "Sent" : "Local only"}</span>
          </div>
          <div class="log-entry-title">${escapeHtml(entry.title)}</div>
          <div class="log-messages">${msgPreviews}</div>
        </div>
      `;
    }).join("");
  });
}

function escapeHtml(text: string): string {
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
}
