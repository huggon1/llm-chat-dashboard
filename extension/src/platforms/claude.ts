import type { CaptureMessagePayload } from "../types/capture";
import type { PlatformAdapter } from "./types";
import {
  buildMessageId,
  cleanTitle,
  normalizeModelName,
  textFromNode,
  toTimestampSeconds,
} from "./shared";

function selectRoleNodes(document: Document): Array<{ role: "user" | "assistant"; node: Element }> {
  const selectors: Array<{ role: "user" | "assistant"; selectors: string[] }> = [
    {
      role: "user",
      selectors: [
        '[data-testid="user-message"]',
        '[data-testid*="user-message"]',
        '[data-message-author="human"]',
        '[data-is-user="true"]',
      ],
    },
    {
      role: "assistant",
      selectors: [
        '[data-testid="assistant-message"]',
        '[data-testid*="assistant-message"]',
        '[data-message-author="assistant"]',
        '[data-is-assistant="true"]',
      ],
    },
  ];

  const results: Array<{ role: "user" | "assistant"; node: Element }> = [];
  for (const group of selectors) {
    let matches: Element[] = [];
    for (const selector of group.selectors) {
      matches = Array.from(document.querySelectorAll(selector));
      if (matches.length > 0) break;
    }
    matches.forEach((node) => results.push({ role: group.role, node }));
  }
  if (results.length > 0) {
    return results.sort((left, right) =>
      left.node === right.node
        ? 0
        : left.node.compareDocumentPosition(right.node) & Node.DOCUMENT_POSITION_FOLLOWING
          ? -1
          : 1
    );
  }

  const generic = Array.from(document.querySelectorAll("article, [role='article']"));
  return generic
    .map((node) => {
      const aria = `${node.getAttribute("aria-label") || ""} ${node.getAttribute("data-testid") || ""}`.toLowerCase();
      const role = aria.includes("user") || aria.includes("human") ? "user" : "assistant";
      return { role, node };
    })
    .filter(({ node }) => textFromNode(node).length > 0);
}

function extractMessages(document: Document): CaptureMessagePayload[] {
  const nodes = selectRoleNodes(document);

  return nodes.map(({ role, node }, index) => {
    const content = textFromNode(node);
    const modelText =
      role === "assistant"
        ? textFromNode(node.querySelector("[data-model], [data-testid*='model'], .text-text-400"))
        : null;

    return {
      id: buildMessageId("claude", role, index, content),
      role,
      content,
      model: normalizeModelName(modelText),
      timestamp: toTimestampSeconds(Date.now()),
    };
  });
}

export const claudeAdapter: PlatformAdapter = {
  platform: "claude",
  network: {
    methods: ["POST"],
    include: [/\/chat_conversations\/.+\/completion/i, /\/chat_messages/i, /\/completion/i],
    exclude: [/telemetry/i, /bootstrap/i, /feature/i, /oauth/i, /feedback/i, /settings/i, /event_logging/i],
  },
  match(location) {
    return location.hostname === "claude.ai";
  },
  extractConversationMeta(document, location) {
    const match = location.pathname.match(/\/chat\/([a-zA-Z0-9-]+)/);
    return {
      conversationId: match?.[1] || "",
      title: cleanTitle(document.title, "Claude chat"),
    };
  },
  extractMessages(document) {
    return extractMessages(document);
  },
  normalizeModel(model) {
    return normalizeModelName(model);
  },
};
