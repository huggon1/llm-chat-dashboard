import type { ConversationSummary } from "../../types/conversation";
import { ConversationCard } from "./ConversationCard";

interface Props {
  conversations: ConversationSummary[];
}

export function ConversationList({ conversations }: Props) {
  if (conversations.length === 0) {
    return (
      <div className="text-center py-12 text-gray-500">
        No conversations yet. Start chatting with ChatGPT and they will appear here.
      </div>
    );
  }

  return (
    <div className="grid gap-3">
      {conversations.map((c) => (
        <ConversationCard key={c.id} conversation={c} />
      ))}
    </div>
  );
}
