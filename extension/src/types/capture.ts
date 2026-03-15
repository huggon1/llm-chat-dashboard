export type PlatformSlug = "chatgpt" | "claude" | "gemini";
export type RawCaptureSource = "network_capture" | "dom_fallback";

export interface CaptureMessagePayload {
  id: string;
  role: string;
  content: string;
  model: string | null;
  timestamp: number;
}

export interface NetworkCapturePayload {
  requestUrl: string;
  method: string;
  status: number;
  requestBody: string;
  responseBody: string;
  contentType: string;
}

export interface DOMSnapshotPayload {
  messages: CaptureMessagePayload[];
}

export interface RawCaptureEvent {
  type: "llm_raw_capture";
  platform: PlatformSlug;
  source: RawCaptureSource;
  conversationId?: string;
  title: string;
  pageUrl: string;
  capturedAt: number;
  contentHash?: string;
  network?: NetworkCapturePayload;
  domSnapshot?: DOMSnapshotPayload;
}

export interface RawCaptureRequest {
  platform: PlatformSlug;
  source: RawCaptureSource;
  conversation_id: string;
  title: string;
  page_url: string;
  captured_at: number;
  request_url?: string;
  method?: string;
  status?: number;
  request_body?: string;
  response_body?: string;
  content_type?: string;
  content_hash?: string;
  dom_snapshot?: DOMSnapshotPayload;
}

export interface ExtensionMessage {
  type:
    | "raw_capture"
    | "get_status"
    | "set_enabled"
    | "set_backend_url"
    | "get_capture_log"
    | "clear_capture_log"
    | "get_delivery_state"
    | "retry_failed";
  data?: RawCaptureEvent;
  enabled?: boolean;
  url?: string;
}

export interface ExtensionSettings {
  enabled: boolean;
  backendUrl: string;
}

export type DeliveryStatus = "pending" | "sending" | "sent" | "failed";

export interface DeliveryQueueEntry {
  id: string;
  platform: PlatformSlug;
  source: RawCaptureSource;
  conversationId: string;
  title: string;
  payload: RawCaptureRequest;
  status: DeliveryStatus;
  attempts: number;
  createdAt: number;
  updatedAt: number;
  lastAttemptAt: number | null;
  lastError: string | null;
}

export const DEFAULT_SETTINGS: ExtensionSettings = {
  enabled: true,
  backendUrl: "http://localhost:8080",
};
