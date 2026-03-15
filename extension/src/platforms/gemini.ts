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
    for (const selector of group.selectors) {
      const nodes = Array.from(document.querySelectorAll(selector));
      if (nodes.length > 0) {
        nodes.forEach((node) => results.push({ role: group.role, node }));
        return results;
      }
    }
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
      /\/_\/.*Bard/i,
      /\/_\/.*batchexecute/i,
      /StreamGenerate/i,
      /GenerateContent/i,
      /BardFrontendService/i,
      /\/api\//i,
    ],
    exclude: [/telemetry/i, /log_event/i, /settings/i, /history/i],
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
