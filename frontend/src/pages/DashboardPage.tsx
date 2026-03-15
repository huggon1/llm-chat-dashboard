import { useMemo, useState } from "react";
import { ActivityHoursChart } from "../components/charts/ActivityHoursChart";
import { ModelDistribution } from "../components/charts/ModelDistribution";
import { PlatformDistribution } from "../components/charts/PlatformDistribution";
import { UsageOverTime } from "../components/charts/UsageOverTime";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { FiltersPanel } from "../components/common/FiltersPanel";
import { HighlightsPanel } from "../components/dashboard/HighlightsPanel";
import { KeywordInsights } from "../components/dashboard/KeywordInsights";
import { StatsCards } from "../components/dashboard/StatsCards";
import {
  useStatsActivityHours,
  useStatsHighlights,
  useStatsKeywords,
  useStatsModels,
  useStatsOverview,
  useStatsPlatforms,
  useStatsUsage,
} from "../hooks/useStats";
import type { DashboardFilters } from "../types/stats";

export function DashboardPage() {
  const [filters, setFilters] = useState<DashboardFilters>({});
  const stableFilters = useMemo(() => filters, [JSON.stringify(filters)]);

  const { data: overview, loading: overviewLoading } = useStatsOverview(stableFilters);
  const { data: usage } = useStatsUsage(stableFilters);
  const { data: models } = useStatsModels(stableFilters);
  const { data: platforms } = useStatsPlatforms(stableFilters);
  const { data: activityHours } = useStatsActivityHours(stableFilters);
  const { data: keywords } = useStatsKeywords(stableFilters, "user");
  const { data: highlights } = useStatsHighlights(stableFilters);

  if (overviewLoading) return <LoadingSpinner />;

  return (
    <div className="space-y-6">
      <section className="grid gap-6 lg:grid-cols-[1.4fr_0.9fr]">
        <div className="rounded-[32px] border border-stone-200 bg-white/85 p-8 shadow-sm">
          <p className="text-xs font-semibold uppercase tracking-[0.28em] text-amber-700">
            Overview
          </p>
          <h1 className="mt-3 max-w-2xl text-4xl font-semibold leading-tight text-stone-950">
            Turn scattered chat history into a searchable, multi-platform analysis surface.
          </h1>
          <p className="mt-4 max-w-2xl text-sm leading-7 text-stone-600">
            Compare platforms, see activity rhythms, surface recurring topics, and prepare the
            data foundation for recurring growth reports.
          </p>
        </div>
        <HighlightsPanel highlights={highlights} />
      </section>

      <FiltersPanel filters={filters} onChange={setFilters} />

      {overview && <StatsCards stats={overview} />}

      <div className="grid gap-6 xl:grid-cols-2">
        <UsageOverTime data={usage} />
        <ModelDistribution data={models} />
        <PlatformDistribution data={platforms} />
        <ActivityHoursChart data={activityHours} />
      </div>

      <KeywordInsights keywords={keywords} />
    </div>
  );
}
