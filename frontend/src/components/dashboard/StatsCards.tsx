import type { StatsOverview } from "../../types/stats";

interface Props {
  stats: StatsOverview;
}

export function StatsCards({ stats }: Props) {
  const cards = [
    { label: "Total Conversations", value: stats.totalConversations },
    { label: "Total Messages", value: stats.totalMessages },
    { label: "Platforms", value: stats.totalPlatforms },
    {
      label: "Avg Messages/Conv",
      value:
        stats.totalConversations > 0
          ? Math.round(stats.totalMessages / stats.totalConversations)
          : 0,
    },
  ];

  return (
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      {cards.map((card) => (
        <div
          key={card.label}
          className="bg-white border border-gray-200 rounded-lg p-4"
        >
          <div className="text-xs text-gray-500 uppercase tracking-wide">
            {card.label}
          </div>
          <div className="text-2xl font-semibold text-gray-900 mt-1">
            {card.value.toLocaleString()}
          </div>
        </div>
      ))}
    </div>
  );
}
