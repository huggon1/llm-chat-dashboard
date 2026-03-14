import { Link } from "react-router-dom";
import type { ConversationDetail as ConvDetail } from "../../types/conversation";
import { MessageBubble } from "./MessageBubble";

interface Props {
  conversation: ConvDetail;
}

export function ConversationDetailView({ conversation }: Props) {
  return (
    <div>
      <div className="mb-4">
        <Link
          to="/conversations"
          className="text-sm text-blue-500 hover:text-blue-700 no-underline"
        >
          &larr; Back to conversations
        </Link>
      </div>

      <div className="bg-white border border-gray-200 rounded-lg p-4 mb-6">
        <h1 className="text-lg font-semibold text-gray-900">
          {conversation.title}
        </h1>
        <div className="mt-2 flex items-center gap-4 text-xs text-gray-500">
          <span>{conversation.platformDisplayName}</span>
          <span>{conversation.messageCount} messages</span>
          {conversation.modelSlug && (
            <span className="px-1.5 py-0.5 bg-blue-50 text-blue-700 rounded">
              {conversation.modelSlug}
            </span>
          )}
          <span>
            {new Date(conversation.createdAt).toLocaleDateString("zh-CN")}
          </span>
        </div>
      </div>

      <div className="space-y-1">
        {conversation.messages.map((msg) => (
          <MessageBubble key={msg.id} message={msg} />
        ))}
      </div>
    </div>
  );
}
