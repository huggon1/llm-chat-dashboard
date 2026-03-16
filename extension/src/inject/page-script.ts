import type { NetworkCapturePayload, RawCaptureEvent } from "../types/capture";
import { getPlatformAdapter } from "../platforms/registry";
import { stableHash } from "../platforms/shared";

(function () {
  if ((window as any).__llmCaptureInstalled) return;
  (window as any).__llmCaptureInstalled = true;

  const adapter = getPlatformAdapter(window.location);
  if (!adapter) return;

  const nativeFetch = window.fetch.bind(window);
  const nativeXHROpen = XMLHttpRequest.prototype.open;
  const nativeXHRSend = XMLHttpRequest.prototype.send;

  function isSameOrigin(url: string): boolean {
    try {
      return new URL(url, window.location.href).origin === window.location.origin;
    } catch {
      return false;
    }
  }

  function hasConversationSignals(value: string): boolean {
    const haystack = value.toLowerCase();
    return [
      "conversation",
      "message",
      "messages",
      "prompt",
      "completion",
      "candidate",
      "content",
      "model",
      "chat",
      "response",
    ].some((term) => haystack.includes(term));
  }

  function shouldInspectRequest(url: string, method: string): boolean {
    const upperMethod = method.toUpperCase();
    if (adapter.network.methods.length > 0 && !adapter.network.methods.includes(upperMethod)) {
      return false;
    }
    if (adapter.network.exclude?.some((pattern) => pattern.test(url))) {
      return false;
    }
    if (adapter.network.include.some((pattern) => pattern.test(url))) {
      return true;
    }
    if (!adapter.network.allowHeuristics) {
      return false;
    }
    if (!isSameOrigin(url)) {
      return false;
    }
    return url.includes("/api/") || url.includes("/_/") || url.includes("/graphql");
  }

  function shouldEmitNetwork(network: NetworkCapturePayload): boolean {
    if (!shouldInspectRequest(network.requestUrl, network.method)) {
      return false;
    }
    if (adapter.network.include.some((pattern) => pattern.test(network.requestUrl))) {
      return true;
    }

    return hasConversationSignals(
      `${network.requestUrl}\n${network.requestBody}\n${network.responseBody}\n${network.contentType}`
    );
  }

  function buildEvent(network: NetworkCapturePayload): RawCaptureEvent | null {
    if (!shouldEmitNetwork(network)) {
      return null;
    }

    const meta = adapter.extractConversationMeta(document, window.location);
    const conversationId =
      adapter.deriveConversationId?.(network, window.location) || meta?.conversationId || "";

    const contentHash = stableHash(
      [
        adapter.platform,
        network.requestUrl,
        network.method,
        String(network.status || 0),
        network.requestBody.slice(0, 10_000),
        network.responseBody.slice(0, 10_000),
      ].join("|")
    );

    return {
      type: "llm_raw_capture",
      platform: adapter.platform,
      source: "network_capture",
      conversationId,
      title: meta?.title || "New chat",
      pageUrl: window.location.href,
      capturedAt: Date.now(),
      contentHash,
      network,
    };
  }

  function emitNetworkCapture(network: NetworkCapturePayload): void {
    const event = buildEvent(network);
    if (!event) return;
    window.postMessage(event, "*");
  }

  function interceptedFetch(
    input: RequestInfo | URL,
    init?: RequestInit
  ): Promise<Response> {
    let url: string;
    let method: string | undefined;

    try {
      if (input instanceof Request) {
        url = input.url;
        method = input.method;
      } else {
        url = typeof input === "string" ? input : input.toString();
        method = init?.method;
      }
    } catch {
      return nativeFetch(input, init);
    }

    const requestMethod = (method || "GET").toUpperCase();
    if (!shouldInspectRequest(url, requestMethod)) {
      return nativeFetch(input, init);
    }

    return extractBody(input, init).then((requestBody) => {
      return nativeFetch(input, init).then((response) => {
        try {
          const clonedResponse = response.clone();
          void readResponseText(clonedResponse).then((responseBody) => {
            emitNetworkCapture({
              requestUrl: url,
              method: requestMethod,
              status: response.status,
              requestBody,
              responseBody,
              contentType: response.headers.get("content-type") || "",
            });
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
  ): Promise<string> {
    try {
      if (input instanceof Request) {
        return (await input.clone().text()) || "";
      }
      if (typeof init?.body === "string") return init.body;
      if (init?.body instanceof URLSearchParams) return init.body.toString();
      if (init?.body instanceof FormData) {
        return JSON.stringify(Array.from(init.body.entries()));
      }
      if (init?.body instanceof Blob) return (await init.body.text()) || "";
      if (init?.body instanceof ArrayBuffer) return new TextDecoder().decode(init.body);
    } catch {}
    return "";
  }

  async function readResponseText(response: Response): Promise<string> {
    if (!response.body) {
      try {
        return (await response.text()) || "";
      } catch {
        return "";
      }
    }

    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let content = "";

    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        if (value) {
          content += decoder.decode(value, { stream: true });
        }
      }
      content += decoder.decode();
      return content;
    } catch {
      return content;
    }
  }

  try {
    Object.defineProperty(window, "fetch", {
      configurable: true,
      enumerable: true,
      get() {
        return interceptedFetch;
      },
      set() {},
    });
  } catch {
    (window as any).fetch = interceptedFetch;
  }

  XMLHttpRequest.prototype.open = function (
    method: string,
    url: string | URL,
    async?: boolean,
    username?: string | null,
    password?: string | null
  ) {
    const requestUrl = typeof url === "string" ? url : url.toString();
    (this as any).__llmCaptureMeta = {
      method: (method || "GET").toUpperCase(),
      requestUrl,
      async,
      username,
      password,
    };
    return nativeXHROpen.call(this, method, url as string, async ?? true, username ?? null, password ?? null);
  };

  XMLHttpRequest.prototype.send = function (body?: Document | XMLHttpRequestBodyInit | null) {
    const meta = (this as any).__llmCaptureMeta;
    if (!meta || !shouldInspectRequest(meta.requestUrl, meta.method)) {
      return nativeXHRSend.call(this, body ?? null);
    }

    const requestBody =
      typeof body === "string"
        ? body
        : body instanceof URLSearchParams
          ? body.toString()
          : body instanceof FormData
            ? JSON.stringify(Array.from(body.entries()))
            : "";

    this.addEventListener("loadend", () => {
      emitNetworkCapture({
        requestUrl: meta.requestUrl,
        method: meta.method,
        status: this.status,
        requestBody,
        responseBody: typeof this.responseText === "string" ? this.responseText : "",
        contentType: this.getResponseHeader("content-type") || "",
      });
    });

    return nativeXHRSend.call(this, body ?? null);
  };
})();
