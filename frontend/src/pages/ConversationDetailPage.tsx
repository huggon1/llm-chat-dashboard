import { useParams } from "react-router-dom";
import { ConversationDetailView } from "../components/conversations/ConversationDetail";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { useConversation } from "../hooks/useConversation";

export function ConversationDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data, loading, error } = useConversation(id ? parseInt(id) : null);

  if (loading) return <LoadingSpinner />;
  if (error) return <div className="text-red-500">{error}</div>;
  if (!data) return <div className="text-gray-500">Conversation not found</div>;

  return <ConversationDetailView conversation={data} />;
}
