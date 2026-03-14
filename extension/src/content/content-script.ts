/**
 * Content Script (ISOLATED world) — runs in chatgpt.com.
 *
 * Listens for postMessage events from the page script (MAIN world)
 * and forwards them to the service worker via chrome.runtime.sendMessage.
 */

// Listen for messages from the page script (MAIN world)
window.addEventListener("message", (event) => {
  if (event.source !== window) return;
  if (event.data?.type !== "llm_capture_turn") return;

  console.log("[LLM Capture] Content script received turn, forwarding to SW");

  chrome.runtime.sendMessage(
    { type: "captured_turn", data: event.data },
    (response) => {
      if (chrome.runtime.lastError) {
        console.error("[LLM Capture] SW sendMessage error:", chrome.runtime.lastError.message);
      } else {
        console.log("[LLM Capture] SW acknowledged:", response);
      }
    }
  );
});

console.log("[LLM Capture] Content script loaded (ISOLATED world)");
