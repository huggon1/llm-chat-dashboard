import { useState } from "react";
import { searchConversations } from "../api/conversations";
import { FiltersPanel } from "../components/common/FiltersPanel";
import { Pagination } from "../components/common/Pagination";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { ConversationList } from "../components/conversations/ConversationList";
import { SearchBar } from "../components/search/SearchBar";
import type { PaginatedResponse, ConversationSummary } from "../types/conversation";
import type { DashboardFilters } from "../types/stats";

export function SearchPage() {
  const [query, setQuery] = useState("");
  const [filters, setFilters] = useState<DashboardFilters>({});
  const [data, setData] = useState<PaginatedResponse<ConversationSummary> | null>(null);
  const [loading, setLoading] = useState(false);

  async function runSearch(nextQuery: string, page = 1) {
    setQuery(nextQuery);
    if (!nextQuery) {
      setData(null);
      return;
    }
    setLoading(true);
    try {
      const result = await searchConversations(nextQuery, page, 20, filters);
      setData(result);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-stone-500">
          Search
        </p>
        <h1 className="mt-2 text-3xl font-semibold text-stone-950">
          Search across titles and message content
        </h1>
      </div>

      <SearchBar onSearch={(value) => void runSearch(value)} />
      <FiltersPanel filters={filters} onChange={setFilters} showQuery={false} />

      {loading && <LoadingSpinner />}
      {data && (
        <div className="space-y-4">
          <p className="rounded-[24px] border border-stone-200 bg-white px-5 py-4 text-sm text-stone-600">
            {data.total} result{data.total !== 1 ? "s" : ""} for "{query}"
          </p>
          <ConversationList conversations={data.data} />
          <Pagination
            page={data.page}
            totalPages={data.totalPages}
            onPageChange={(page) => void runSearch(query, page)}
          />
        </div>
      )}
    </div>
  );
}
