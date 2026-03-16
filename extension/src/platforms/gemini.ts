import type { CaptureMessagePayload } from "../types/capture";
import type { PlatformAdapter } from "./types";
import {
  buildMessageId,
  cleanTitle,
  normalizeModelName,
  textFromNode,
  toTimestampSeconds,
} from "./shared";

function getGeminiRoleNodes(document: Document): Array<{ role: "user" | "assistant"; node: Element }> {
  const candidates: Array<{ role: "user" | "assistant"; selectors: string[] }> = [
    {
      role: "user",
      selectors: [
        "user-query",
        '[data-test-id="user-query"]',
        '[data-testid="user-message"]',
        '[data-message-author="user"]',
      ],
    },
    {
      role: "assistant",
      selectors: [
        "model-response",
        "message-content",
        '[data-test-id="model-response"]',
        '[data-message-author="assistant"]',
      ],
    },
  ];

  const results: Array<{ role: "user" | "assistant"; node: Element }> = [];
  for (const group of candidates) {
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

  return Array.from(document.querySelectorAll("article, [role='listitem']"))
    .map((node) => {
      const attrs = `${node.getAttribute("aria-label") || ""} ${node.className || ""}`.toLowerCase();
      const role = attrs.includes("user") ? "user" : "assistant";
      return { role, node };
    })
    .filter(({ node }) => textFromNode(node).length > 0);
}

function extractMessages(document: Document): CaptureMessagePayload[] {
  return getGeminiRoleNodes(document).map(({ role, node }, index) => {
    const content = textFromNode(node);
    const modelText =
      role === "assistant"
        ? textFromNode(node.querySelector("[data-model], .model-name, .response-container__model"))
        : null;

    return {
      id: buildMessageId("gemini", role, index, content),
      role,
      content,
      model: normalizeModelName(modelText),
      timestamp: toTimestampSeconds(Date.now()),
    };
  });
}

export const geminiAdapter: PlatformAdapter = {
  platform: "gemini",
  network: {
    methods: ["POST"],
    include: [
      /StreamGenerate/i,
      /GenerateContent/i,
      /BardFrontendService/i,
      /rpcids=hNvQHb/i,
      /rpcids=otAQ7b/i,
    ],
    exclude: [/telemetry/i, /log_event/i, /settings/i, /history/i, /rpcids=ESY5D/i, /rpcids=PCck7e/i, /rpcids=aPya6c/i],
  },
  match(location) {
    return location.hostname === "gemini.google.com";
  },
  extractConversationMeta(document, location) {
    const pathId = location.pathname.split("/").filter(Boolean).at(-1);
    const searchId = new URLSearchParams(location.search).get("conversation");
    return {
      conversationId: searchId || (pathId && pathId !== "app" ? pathId : "") || "",
      title: cleanTitle(document.title, "Gemini chat"),
    };
  },
  extractMessages(document) {
    return extractMessages(document);
  },
  normalizeModel(model) {
    return normalizeModelName(model);
  },
};
