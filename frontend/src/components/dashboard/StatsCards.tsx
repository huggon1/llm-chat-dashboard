import type { StatsOverview } from "../../types/stats";

interface Props {
  stats: StatsOverview;
}

export function StatsCards({ stats }: Props) {
  const cards = [
    { label: "Total Conversations", value: stats.totalConversations, tone: "amber" },
    { label: "Total Messages", value: stats.totalMessages, tone: "stone" },
    { label: "Platforms", value: stats.totalPlatforms, tone: "teal" },
    {
      label: "Avg Messages/Conv",
      value:
        stats.totalConversations > 0
          ? Math.round(stats.totalMessages / stats.totalConversations)
          : 0,
      tone: "rose",
    },
  ];

  return (
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      {cards.map((card) => (
        <div
          key={card.label}
          className={`rounded-[24px] border p-5 shadow-sm ${
            card.tone === "amber"
              ? "border-amber-200 bg-amber-50"
              : card.tone === "teal"
                ? "border-teal-200 bg-teal-50"
                : card.tone === "rose"
                  ? "border-rose-200 bg-rose-50"
                  : "border-stone-200 bg-white"
          }`}
        >
          <div className="text-xs uppercase tracking-[0.2em] text-stone-500">
            {card.label}
          </div>
          <div className="mt-2 text-3xl font-semibold text-stone-950">
            {card.value.toLocaleString()}
          </div>
          {card.label === "Platforms" && stats.earliest ? (
            <div className="mt-2 text-xs text-stone-500">
              Since {new Date(stats.earliest).toLocaleDateString()}
            </div>
          ) : null}
        </div>
      ))}
    </div>
  );
}
