import type { KeywordStat } from "../../types/stats";

export function KeywordInsights({ keywords }: { keywords: KeywordStat[] }) {
  return (
    <div className="rounded-[28px] border border-stone-200 bg-white p-5 shadow-sm">
      <h3 className="text-sm font-semibold uppercase tracking-[0.2em] text-stone-500">
        Keyword signals
      </h3>
      <div className="mt-4 flex flex-wrap gap-3">
        {keywords.length === 0 ? (
          <p className="text-sm text-stone-400">No keyword data yet.</p>
        ) : (
          keywords.map((keyword) => (
            <div
              key={keyword.keyword}
              className="rounded-full border border-amber-200 bg-amber-50 px-4 py-2 text-sm text-amber-900"
            >
              <span className="font-semibold">{keyword.keyword}</span>
              <span className="ml-2 text-amber-700/80">{keyword.count}</span>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
