/** Message sent from page script to content script via postMessage */
export interface CapturedTurn {
  type: "llm_capture_turn";
  conversationId: string;
  title: string;
  userMessage: {
    id: string;
    content: string;
    timestamp: number;
  };
  assistantMessage: {
    id: string;
    content: string;
    model: string | null;
    timestamp: number;
  };
}

/** Full capture payload sent to the Go backend */
export interface CapturePayload {
  platform: string;
  conversation_id: string;
  title: string;
  messages: CaptureMessagePayload[];
}

export interface CaptureMessagePayload {
  id: string;
  role: string;
  content: string;
  model: string | null;
  timestamp: number;
}

/** Internal message between content script and service worker */
export interface ExtensionMessage {
  type: "captured_turn";
  data: CapturedTurn;
}

/** Settings stored in chrome.storage */
export interface ExtensionSettings {
  enabled: boolean;
  backendUrl: string;
}

export const DEFAULT_SETTINGS: ExtensionSettings = {
  enabled: true,
  backendUrl: "http://localhost:8080",
};
