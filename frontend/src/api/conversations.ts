import { apiFetch } from "./client";
import type {
  ConversationDetail,
  ConversationFilters,
  ConversationSummary,
  PaginatedResponse,
} from "../types/conversation";

function buildQuery(
  page: number,
  perPage: number,
  filters: ConversationFilters = {}
): string {
  const params = new URLSearchParams();
  params.set("page", String(page));
  params.set("per_page", String(perPage));

  Object.entries(filters).forEach(([key, value]) => {
    if (value === undefined || value === "" || value === null) return;
    if (key === "query") {
      params.set("q", String(value));
      return;
    }
    if (key === "minMessages") {
      params.set("min_messages", String(value));
      return;
    }
    params.set(key, String(value));
  });

  return params.toString();
}

export function listConversations(
  page = 1,
  perPage = 20,
  filters: ConversationFilters = {}
): Promise<PaginatedResponse<ConversationSummary>> {
  return apiFetch(`/conversations?${buildQuery(page, perPage, filters)}`);
}

export function getConversation(id: number): Promise<ConversationDetail> {
  return apiFetch(`/conversations/${id}`);
}

export function searchConversations(
  query: string,
  page = 1,
  perPage = 20,
  filters: ConversationFilters = {}
): Promise<PaginatedResponse<ConversationSummary>> {
  return apiFetch(
    `/search?${buildQuery(page, perPage, { ...filters, query })}`
  );
}
