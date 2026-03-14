import { useState, useCallback } from "react";
import { SearchBar } from "../components/search/SearchBar";
import { ConversationList } from "../components/conversations/ConversationList";
import { Pagination } from "../components/common/Pagination";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { searchConversations } from "../api/conversations";
import type {
  ConversationSummary,
  PaginatedResponse,
} from "../types/conversation";

export function SearchPage() {
  const [query, setQuery] = useState("");
  const [data, setData] = useState<PaginatedResponse<ConversationSummary> | null>(null);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);

  const handleSearch = useCallback(
    async (q: string) => {
      setQuery(q);
      if (!q) {
        setData(null);
        return;
      }
      setLoading(true);
      try {
        const result = await searchConversations(q, page);
        setData(result);
      } catch {
        // ignore
      } finally {
        setLoading(false);
      }
    },
    [page]
  );

  const handlePageChange = (newPage: number) => {
    setPage(newPage);
    if (query) {
      searchConversations(query, newPage).then(setData);
    }
  };

  return (
    <div>
      <h1 className="text-2xl font-semibold text-gray-900 mb-4">Search</h1>
      <SearchBar onSearch={handleSearch} />

      <div className="mt-6">
        {loading && <LoadingSpinner />}
        {data && (
          <>
            <p className="text-sm text-gray-500 mb-3">
              {data.total} result{data.total !== 1 ? "s" : ""} for "{query}"
            </p>
            <ConversationList conversations={data.data} />
            <Pagination
              page={data.page}
              totalPages={data.totalPages}
              onPageChange={handlePageChange}
            />
          </>
        )}
      </div>
    </div>
  );
}
