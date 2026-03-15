import { useState, useEffect } from "react";
import { getConversation } from "../api/conversations";
import type { ConversationDetail } from "../types/conversation";

export function useConversation(id: number | null) {
  const [data, setData] = useState<ConversationDetail | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (id === null) return;

    let active = true;

    const load = (showSpinner: boolean) => {
      if (showSpinner) setLoading(true);
      setError(null);
      getConversation(id)
        .then((value) => {
          if (active) setData(value);
        })
        .catch((err) => {
          if (active) setError(err instanceof Error ? err.message : "Failed to load");
        })
        .finally(() => {
          if (active) setLoading(false);
        });
    };

    load(true);
    const timer = window.setInterval(() => load(false), 5000);

    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, [id]);

  return { data, loading, error };
}
