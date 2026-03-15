import { Link } from "react-router-dom";
import type { StatHighlights } from "../../types/stats";

export function HighlightsPanel({ highlights }: { highlights: StatHighlights | null }) {
  return (
    <div className="rounded-[28px] border border-stone-200 bg-stone-950 p-6 text-stone-50 shadow-lg">
      <p className="text-xs font-semibold uppercase tracking-[0.25em] text-stone-400">
        Insight pulse
      </p>
      <h2 className="mt-3 text-2xl font-semibold">
        {highlights?.mostActiveConversationTitle || "Waiting for more conversations"}
      </h2>
      <p className="mt-3 text-sm leading-6 text-stone-300">
        {highlights?.mostActiveConversationId
          ? `Most active thread reached ${highlights.mostActiveConversationCount} messages. Top platform: ${highlights.topPlatform || "unknown"}, top model: ${highlights.topModel || "unknown"}.`
          : "Once your data grows, this panel will surface standout threads, platform shifts, and model preferences."}
      </p>
      {highlights?.mostActiveConversationId ? (
        <Link
          to={`/conversations/${highlights.mostActiveConversationId}`}
          className="mt-5 inline-flex rounded-full bg-amber-300 px-4 py-2 text-sm font-semibold text-stone-950 no-underline transition hover:bg-amber-200"
        >
          Open top conversation
        </Link>
      ) : null}
    </div>
  );
}
