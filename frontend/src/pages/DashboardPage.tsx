import { StatsCards } from "../components/dashboard/StatsCards";
import { UsageOverTime } from "../components/charts/UsageOverTime";
import { ModelDistribution } from "../components/charts/ModelDistribution";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { useStatsOverview, useStatsUsage, useStatsModels } from "../hooks/useStats";

export function DashboardPage() {
  const { data: overview, loading: overviewLoading } = useStatsOverview();
  const { data: usage } = useStatsUsage();
  const { data: models } = useStatsModels();

  if (overviewLoading) return <LoadingSpinner />;

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold text-gray-900">Dashboard</h1>

      {overview && <StatsCards stats={overview} />}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <UsageOverTime data={usage} />
        <ModelDistribution data={models} />
      </div>
    </div>
  );
}
