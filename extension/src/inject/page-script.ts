/**
 * Page Script (MAIN world) — runs directly in the ChatGPT page context.
 *
 * Monkey-patches window.fetch to intercept:
 * - POST /backend-api/conversation — capture user message + stream assistant response
 *
 * Uses Object.defineProperty to prevent ChatGPT's JS from overwriting our patch.
 * Sends captured data via window.postMessage to the content script (ISOLATED world).
 */

import { SSEAccumulator } from "../utils/sse-parser";

(function () {
  if ((window as any).__llmCaptureInstalled) return;
  (window as any).__llmCaptureInstalled = true;

  console.log("[LLM Capture] Page script loaded, patching fetch...");

  const nativeFetch = window.fetch.bind(window);

  // Our patched fetch function
  function interceptedFetch(
    input: RequestInfo | URL,
    init?: RequestInit
  ): Promise<Response> {
    let url: string;
    let method: string | undefined;
    let bodyText: string | null = null;

    // Handle both (url, init) and (Request) calling conventions
    try {
      if (input instanceof Request) {
        url = input.url;
        method = input.method;
      } else {
        url = typeof input === "string" ? input : input.toString();
        method = init?.method;
      }
    } catch (e) {
      return nativeFetch(input, init);
    }

    // Match both logged-in (/backend-api/) and anonymous (/backend-anon/f/) paths
    const isConversationPost =
      (url.includes("/backend-api/conversation") ||
        url.includes("/backend-anon/f/conversation")) &&
      !url.includes("/conversations") &&
      !url.includes("/conversation/prepare") &&
      (method?.toUpperCase() === "POST" || (!method && init?.body));

    if (!isConversationPost) {
      return nativeFetch(input, init);
    }

    console.log("[LLM Capture] Intercepted conversation POST:", url);

    // Extract body text from request
    const bodyPromise = extractBody(input, init);

    return bodyPromise.then((extractedBody) => {
      bodyText = extractedBody;

      // Parse user message from body
      let userMessageId = "";
      let userContent = "";
      let conversationId = "";

      try {
        if (bodyText) {
          const parsed = JSON.parse(bodyText);
          userContent =
            parsed.messages?.[0]?.content?.parts?.join("") ||
            (typeof parsed.messages?.[0]?.content === "string"
              ? parsed.messages[0].content
              : "") ||
            "";
          userMessageId = parsed.messages?.[0]?.id || crypto.randomUUID();
          conversationId = parsed.conversation_id || "";
          console.log(
            "[LLM Capture] User message parsed:",
            userContent.slice(0, 80) + (userContent.length > 80 ? "..." : "")
          );
        } else {
          console.log("[LLM Capture] Could not extract body text");
        }
      } catch (e) {
        console.warn("[LLM Capture] Body parse error:", e);
      }

      // Call native fetch
      return nativeFetch(input, init).then((response) => {
        // Clone and read SSE stream in background
        try {
          const clonedResponse = response.clone();
          readStream(clonedResponse, {
            userMessageId,
            userContent,
            conversationId,
          }).catch((err) => {
            console.warn("[LLM Capture] readStream error:", err);
          });
        } catch (cloneErr) {
          console.warn("[LLM Capture] Response clone error:", cloneErr);
        }
        return response;
      });
    });
  }

  async function extractBody(
    input: RequestInfo | URL,
    init?: RequestInit
  ): Promise<string | null> {
    try {
      if (input instanceof Request) {
        return await input.clone().text();
      }
      if (init?.body) {
        if (typeof init.body === "string") {
          return init.body;
        }
        // ArrayBuffer, Blob, etc — try to decode
        if (init.body instanceof ArrayBuffer) {
          return new TextDecoder().decode(init.body);
        }
        if (init.body instanceof Blob) {
          return await init.body.text();
        }
      }
    } catch {}
    return null;
  }

  // Use Object.defineProperty to protect our fetch patch from being overwritten
  try {
    Object.defineProperty(window, "fetch", {
      configurable: true,
      enumerable: true,
      get() {
        return interceptedFetch;
      },
      set(_newFetch) {
        // Silently ignore — keep our interception in place
        // nativeFetch already points to the real browser fetch
        console.log(
          "[LLM Capture] Blocked fetch reassignment, interception preserved"
        );
      },
    });
    console.log("[LLM Capture] Fetch protected via Object.defineProperty");
  } catch (e) {
    // Fallback: simple assignment
    console.warn(
      "[LLM Capture] defineProperty failed, using simple assignment"
    );
    (window as any).fetch = interceptedFetch;
  }

  async function readStream(
    response: Response,
    context: {
      userMessageId: string;
      userContent: string;
      conversationId: string;
    }
  ): Promise<void> {
    if (!response.body) {
      console.log("[LLM Capture] No response body to read");
      return;
    }

    console.log("[LLM Capture] Starting SSE stream read...");

    const accumulator = new SSEAccumulator();
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let chunkCount = 0;

    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        chunkCount++;
        const chunk = decoder.decode(value, { stream: true });
        accumulator.feed(chunk);
      }
    } catch (err) {
      console.warn(
        "[LLM Capture] Stream read error after",
        chunkCount,
        "chunks:",
        err
      );
      // Still try to get a result from what we've accumulated
    }

    console.log(
      "[LLM Capture] Stream read complete,",
      chunkCount,
      "chunks processed"
    );

    const result = accumulator.getResult();
    if (!result) {
      console.log(
        "[LLM Capture] No assistant message extracted from stream (messageId or content missing)"
      );
      return;
    }

    if (!context.userContent) {
      console.log("[LLM Capture] No user content captured, skipping");
      return;
    }

    const finalConvId = result.conversationId || context.conversationId;
    if (!finalConvId) {
      console.log("[LLM Capture] No conversation ID found, skipping");
      return;
    }

    const title = getConversationTitle();

    const message = {
      type: "llm_capture_turn" as const,
      conversationId: finalConvId,
      title: title,
      userMessage: {
        id: context.userMessageId,
        content: context.userContent,
        timestamp: Date.now() / 1000,
      },
      assistantMessage: {
        id: result.messageId,
        content: result.content,
        model: result.model,
        timestamp: Date.now() / 1000,
      },
    };

    console.log("[LLM Capture] Sending captured turn:", {
      conversationId: finalConvId,
      title,
      userLen: context.userContent.length,
      assistantLen: result.content.length,
      model: result.model,
    });

    window.postMessage(message, "*");
    console.log("[LLM Capture] postMessage sent successfully");
  }

  function getConversationTitle(): string {
    const title = document.title || "";
    if (title.endsWith(" - ChatGPT")) return title.slice(0, -10);
    if (title.endsWith(" | ChatGPT")) return title.slice(0, -10);
    if (title === "ChatGPT") return "New chat";
    return title || "New chat";
  }
})();
