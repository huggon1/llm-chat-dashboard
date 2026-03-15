import { useState } from "react";
import { Pagination } from "../components/common/Pagination";
import { FiltersPanel } from "../components/common/FiltersPanel";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { ConversationList } from "../components/conversations/ConversationList";
import { useConversations } from "../hooks/useConversations";
import type { DashboardFilters } from "../types/stats";

export function ConversationsPage() {
  const [filters, setFilters] = useState<DashboardFilters>({});
  const { data, loading, error, page, setPage } = useConversations(filters);

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-stone-500">
          Archive
        </p>
        <h1 className="mt-2 text-3xl font-semibold text-stone-950">Conversation browser</h1>
      </div>

      <FiltersPanel filters={filters} onChange={setFilters} />

      {loading && <LoadingSpinner />}
      {error && <div className="text-red-500 text-sm">{error}</div>}
      {data && (
        <div className="space-y-4">
          <div className="rounded-[24px] border border-stone-200 bg-white px-5 py-4 text-sm text-stone-600">
            Showing {data.data.length} conversations out of {data.total}
          </div>
          <ConversationList conversations={data.data} />
          <Pagination page={page} totalPages={data.totalPages} onPageChange={setPage} />
        </div>
      )}
    </div>
  );
}
