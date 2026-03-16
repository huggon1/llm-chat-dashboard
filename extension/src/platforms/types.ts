import type {
  CaptureMessagePayload,
  NetworkCapturePayload,
  PlatformSlug,
} from "../types/capture";

export interface ConversationMeta {
  conversationId: string;
  title: string;
}

export interface NetworkMatcher {
  methods: string[];
  include: RegExp[];
  exclude?: RegExp[];
  allowHeuristics?: boolean;
}

export interface PlatformAdapter {
  platform: PlatformSlug;
  network: NetworkMatcher;
  match(location: Location): boolean;
  extractConversationMeta(
    document: Document,
    location: Location
  ): ConversationMeta | null;
  extractMessages?(document: Document, location: Location): CaptureMessagePayload[];
  deriveConversationId?(payload: NetworkCapturePayload, location: Location): string;
  normalizeModel(model: string | null): string | null;
}
