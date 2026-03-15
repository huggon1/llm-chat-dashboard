import { useCallback, useEffect, useState } from "react";
import { listConversations } from "../api/conversations";
import type {
  ConversationFilters,
  ConversationSummary,
  PaginatedResponse,
} from "../types/conversation";

export function useConversations(
  filters: ConversationFilters,
  initialPage = 1,
  perPage = 20
) {
  const [data, setData] = useState<PaginatedResponse<ConversationSummary> | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [page, setPage] = useState(initialPage);

  const fetch = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await listConversations(page, perPage, filters);
      setData(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load");
    } finally {
      setLoading(false);
    }
  }, [page, perPage, JSON.stringify(filters)]);

  useEffect(() => {
    fetch();
  }, [fetch]);

  useEffect(() => {
    const timer = window.setInterval(() => {
      void fetch();
    }, 5000);
    return () => window.clearInterval(timer);
  }, [fetch]);

  useEffect(() => {
    setPage(1);
  }, [JSON.stringify(filters)]);

  return { data, loading, error, page, setPage, refetch: fetch };
}
