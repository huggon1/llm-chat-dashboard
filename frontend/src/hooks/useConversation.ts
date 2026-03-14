import { useState, useEffect } from "react";
import { getConversation } from "../api/conversations";
import type { ConversationDetail } from "../types/conversation";

export function useConversation(id: number | null) {
  const [data, setData] = useState<ConversationDetail | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (id === null) return;

    setLoading(true);
    setError(null);
    getConversation(id)
      .then(setData)
      .catch((err) =>
        setError(err instanceof Error ? err.message : "Failed to load")
      )
      .finally(() => setLoading(false));
  }, [id]);

  return { data, loading, error };
}
