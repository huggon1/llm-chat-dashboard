import { ConversationList } from "../components/conversations/ConversationList";
import { Pagination } from "../components/common/Pagination";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { useConversations } from "../hooks/useConversations";

export function ConversationsPage() {
  const { data, loading, error, page, setPage } = useConversations();

  return (
    <div>
      <h1 className="text-2xl font-semibold text-gray-900 mb-4">
        Conversations
      </h1>

      {loading && <LoadingSpinner />}
      {error && <div className="text-red-500 text-sm">{error}</div>}
      {data && (
        <>
          <ConversationList conversations={data.data} />
          <Pagination
            page={page}
            totalPages={data.totalPages}
            onPageChange={setPage}
          />
        </>
      )}
    </div>
  );
}
