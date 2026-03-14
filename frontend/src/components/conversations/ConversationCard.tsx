import { Link } from "react-router-dom";
import type { ConversationSummary } from "../../types/conversation";

interface Props {
  conversation: ConversationSummary;
}

export function ConversationCard({ conversation }: Props) {
  const date = new Date(conversation.updatedAt).toLocaleDateString("zh-CN", {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });

  return (
    <Link
      to={`/conversations/${conversation.id}`}
      className="block bg-white border border-gray-200 rounded-lg p-4 hover:border-blue-300 hover:shadow-sm transition no-underline"
    >
      <h3 className="text-sm font-medium text-gray-900 truncate">
        {conversation.title}
      </h3>
      <div className="mt-2 flex items-center gap-3 text-xs text-gray-500">
        <span>{date}</span>
        <span>{conversation.messageCount} messages</span>
        {conversation.modelSlug && (
          <span className="px-1.5 py-0.5 bg-blue-50 text-blue-700 rounded">
            {conversation.modelSlug}
          </span>
        )}
      </div>
    </Link>
  );
}
