import type { PlatformAdapter } from "./types";
import {
  buildMessageId,
  cleanTitle,
  normalizeModelName,
  textFromNode,
  toTimestampSeconds,
} from "./shared";

function selectRoleNodes(document: Document): Array<{ role: "user" | "assistant"; node: Element }> {
  const roleNodes = Array.from(document.querySelectorAll("[data-message-author-role]"));
  if (roleNodes.length > 0) {
    return roleNodes
      .map((node) => {
        const role = node.getAttribute("data-message-author-role") === "user" ? "user" : "assistant";
        return { role, node };
      })
      .filter(({ node }) => textFromNode(node).length > 0);
  }

  return Array.from(document.querySelectorAll("article, [role='article']"))
    .map((node) => {
      const attrs = `${node.getAttribute("aria-label") || ""} ${node.getAttribute("data-testid") || ""}`.toLowerCase();
      const role = attrs.includes("user") ? "user" : "assistant";
      return { role, node };
    })
    .filter(({ node }) => textFromNode(node).length > 0);
}

function extractMessages(document: Document) {
  return selectRoleNodes(document).map(({ role, node }, index) => ({
    id: buildMessageId("chatgpt", role, index, textFromNode(node)),
    role,
    content: textFromNode(node),
    model:
      role === "assistant"
        ? normalizeModelName(textFromNode(node.querySelector("[data-testid*='model'], [data-model]")))
        : null,
    timestamp: toTimestampSeconds(Date.now()),
  }));
}

export const chatgptAdapter: PlatformAdapter = {
  platform: "chatgpt",
  network: {
    methods: ["POST"],
    include: [/\/backend-api\/conversation/i, /\/backend-anon\/f\/conversation/i],
    exclude: [/\/conversations/i, /\/conversation\/prepare/i],
  },
  match(location) {
    return location.hostname === "chatgpt.com";
  },
  extractConversationMeta(_document, location) {
    const match = location.pathname.match(/\/c\/([a-zA-Z0-9-]+)/);
    return {
      conversationId: match?.[1] || "",
      title: cleanTitle(document.title, "New chat"),
    };
  },
  deriveConversationId(payload) {
    const requestMatch = payload.requestBody.match(/"conversation_id"\s*:\s*"([^"]+)"/i);
    if (requestMatch?.[1]) {
      return requestMatch[1];
    }
    const responseMatch = payload.responseBody.match(/"conversation_id"\s*:\s*"([^"]+)"/i);
    return responseMatch?.[1] || "";
  },
  extractMessages(document) {
    return extractMessages(document);
  },
  normalizeModel(model) {
    return normalizeModelName(model);
  },
};
