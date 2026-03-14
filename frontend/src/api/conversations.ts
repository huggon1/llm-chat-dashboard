import { apiFetch } from "./client";
import type {
  ConversationSummary,
  ConversationDetail,
  PaginatedResponse,
} from "../types/conversation";

export function listConversations(
  page = 1,
  perPage = 20
): Promise<PaginatedResponse<ConversationSummary>> {
  return apiFetch(`/conversations?page=${page}&per_page=${perPage}`);
}

export function getConversation(id: number): Promise<ConversationDetail> {
  return apiFetch(`/conversations/${id}`);
}

export function searchConversations(
  query: string,
  page = 1,
  perPage = 20
): Promise<PaginatedResponse<ConversationSummary>> {
  return apiFetch(
    `/search?q=${encodeURIComponent(query)}&page=${page}&per_page=${perPage}`
  );
}
