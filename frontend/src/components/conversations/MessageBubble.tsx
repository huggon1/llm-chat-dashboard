import type { Message } from "../../types/conversation";

interface Props {
  message: Message;
}

export function MessageBubble({ message }: Props) {
  const isUser = message.role === "user";
  const isSystem = message.role === "system";

  if (isSystem) return null;

  return (
    <div className={`flex ${isUser ? "justify-end" : "justify-start"} mb-4`}>
      <div
        className={`max-w-[80%] rounded-lg px-4 py-3 ${
          isUser
            ? "bg-blue-500 text-white"
            : "bg-white border border-gray-200 text-gray-800"
        }`}
      >
        <div className="text-xs mb-1 opacity-60">
          {isUser ? "You" : message.modelSlug || "Assistant"}
        </div>
        <div className="text-sm whitespace-pre-wrap break-words">
          {message.content}
        </div>
        {message.createdAt && (
          <div className="text-xs mt-2 opacity-40">
            {new Date(message.createdAt).toLocaleTimeString("zh-CN")}
          </div>
        )}
      </div>
    </div>
  );
}
