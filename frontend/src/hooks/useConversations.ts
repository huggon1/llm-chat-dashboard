import { useState, useEffect, useCallback } from "react";
import { listConversations } from "../api/conversations";
import type {
  ConversationSummary,
  PaginatedResponse,
} from "../types/conversation";

export function useConversations(initialPage = 1, perPage = 20) {
  const [data, setData] = useState<PaginatedResponse<ConversationSummary> | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [page, setPage] = useState(initialPage);

  const fetch = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await listConversations(page, perPage);
      setData(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load");
    } finally {
      setLoading(false);
    }
  }, [page, perPage]);

  useEffect(() => {
    fetch();
  }, [fetch]);

  return { data, loading, error, page, setPage, refetch: fetch };
}
