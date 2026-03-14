/**
 * Parse a ChatGPT SSE stream and extract the final assistant message.
 *
 * ChatGPT uses "delta_encoding v1" — compressed JSON patches:
 *   - {p, o, v, c} — full patch (path, operation, value, checksum)
 *   - {o, v, c}    — same path as previous, new operation
 *   - {v, c}       — same path AND operation as previous, new value
 *   - {type, ...}  — control/metadata events
 *   data: [DONE]
 */

export interface ParsedSSEResult {
  messageId: string;
  content: string;
  model: string | null;
  conversationId: string;
  title: string;
}

export function parseSSEChunk(line: string): any | null {
  if (!line.startsWith("data: ")) return null;
  const data = line.slice(6).trim();
  if (data === "[DONE]") return null;
  try {
    return JSON.parse(data);
  } catch {
    return null;
  }
}

export class SSEAccumulator {
  private messageId = "";
  private content = "";
  private model: string | null = null;
  private conversationId = "";
  private title = "";
  private buffer = "";
  private parsedCount = 0;

  // Delta encoding state — track last path and operation
  private lastPath = "";
  private lastOp = "";

  feed(chunk: string): void {
    this.buffer += chunk;

    const lines = this.buffer.split("\n");
    this.buffer = lines.pop() || "";

    for (const line of lines) {
      const trimmed = line.trim();
      if (!trimmed || !trimmed.startsWith("data: ")) continue;

      const parsed = parseSSEChunk(trimmed);
      if (!parsed || typeof parsed === "string") continue;

      this.parsedCount++;

      // === Control/metadata events with 'type' field ===
      if (parsed.type !== undefined) {
        if (parsed.conversation_id) this.conversationId = parsed.conversation_id;
        if (parsed.message_id) this.messageId = parsed.message_id;
        continue;
      }

      // === Patch events: resolve path and operation using delta inheritance ===
      if (parsed.v !== undefined) {
        const p: string = parsed.p !== undefined ? parsed.p : this.lastPath;
        const o: string = parsed.o !== undefined ? parsed.o : this.lastOp;

        if (parsed.p !== undefined) this.lastPath = parsed.p;
        if (parsed.o !== undefined) this.lastOp = parsed.o;

        this.handlePatch(p, o, parsed.v);
        continue;
      }

      // === Legacy format: {message: {...}, conversation_id: "..."} ===
      if (parsed.message) {
        this.handleLegacy(parsed);
        continue;
      }
    }
  }

  private handlePatch(path: string, op: string, v: any): void {
    // === Array of sub-patches: p="" o="patch" v=[{p, o, v}, ...] ===
    if (Array.isArray(v)) {
      for (const sub of v) {
        if (sub && typeof sub === "object" && sub.v !== undefined) {
          this.applySubPatch(sub.p || "", sub.o || "", sub.v);
        }
      }
      return;
    }

    // Root add — initial conversation state or new message node
    if (path === "" && op === "add" && v && typeof v === "object") {
      if (v.conversation_id) this.conversationId = v.conversation_id;
      this.extractFromMessage(v.message);
      return;
    }

    // Apply as a single sub-patch for non-root paths
    this.applySubPatch(path, op, v);
  }

  private applySubPatch(path: string, op: string, v: any): void {
    // Append/add/replace text in content parts
    if (path.includes("/content/parts") && typeof v === "string") {
      if (op === "append") {
        this.content += v;
      } else if (op === "add" && !this.content) {
        this.content = v;
      } else if (op === "replace") {
        this.content = v;
      }
      return;
    }

    // Patch message metadata (model_slug, etc.)
    if (path.includes("/metadata") && v && typeof v === "object") {
      if (v.model_slug) this.model = v.model_slug;
      return;
    }

    // Extract conversation_id
    if (path === "/conversation_id" && typeof v === "string") {
      this.conversationId = v;
      return;
    }

    // Extract message data
    if (path === "/message" && v && typeof v === "object") {
      this.extractFromMessage(v);
      return;
    }
  }

  private extractFromMessage(msg: any): void {
    if (!msg || typeof msg !== "object") return;

    if (msg.author?.role === "assistant") {
      if (msg.id) this.messageId = msg.id;
      if (msg.content?.parts) {
        const text = msg.content.parts
          .filter((p: any) => typeof p === "string")
          .join("");
        if (text) this.content = text;
      }
      if (msg.metadata?.model_slug) this.model = msg.metadata.model_slug;
    }
  }

  private handleLegacy(parsed: any): void {
    const msg = parsed.message;
    if (!msg || msg.author?.role !== "assistant") return;

    if (msg.id) this.messageId = msg.id;
    if (msg.content?.parts) {
      const textParts = msg.content.parts.filter((p: any) => typeof p === "string");
      if (textParts.length > 0) this.content = textParts.join("");
    }
    if (msg.metadata?.model_slug) this.model = msg.metadata.model_slug;
    if (parsed.conversation_id) this.conversationId = parsed.conversation_id;
  }

  getResult(): ParsedSSEResult | null {
    console.log("[LLM Capture SSE] getResult:", {
      hasContent: this.content.length > 0,
      contentLen: this.content.length,
      messageId: this.messageId ? "set" : "empty",
      model: this.model,
      convId: this.conversationId ? "set" : "empty",
      parsedCount: this.parsedCount,
    });

    if (!this.content) return null;

    const messageId = this.messageId || crypto.randomUUID();
    return {
      messageId,
      content: this.content,
      model: this.model,
      conversationId: this.conversationId,
      title: this.title,
    };
  }

  setTitle(title: string): void {
    this.title = title;
  }

  reset(): void {
    this.messageId = "";
    this.content = "";
    this.model = null;
    this.conversationId = "";
    this.title = "";
    this.buffer = "";
    this.parsedCount = 0;
    this.lastPath = "";
    this.lastOp = "";
  }
}
