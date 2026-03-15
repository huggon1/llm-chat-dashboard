import { useEffect, useState } from "react";
import {
  getStatsActivityHours,
  getStatsHighlights,
  getStatsKeywords,
  getStatsModels,
  getStatsOverview,
  getStatsPlatforms,
  getStatsUsage,
} from "../api/stats";
import type {
  ActivityHour,
  DashboardFilters,
  KeywordStat,
  ModelStat,
  PlatformStat,
  StatHighlights,
  StatsOverview,
  UsagePoint,
} from "../types/stats";

function useAsyncState<T>(loader: () => Promise<T>, deps: unknown[], initial: T) {
  const [data, setData] = useState<T>(initial);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    const load = (showSpinner: boolean) => {
      if (showSpinner) setLoading(true);
      setError(null);

      loader()
        .then((value) => {
          if (active) setData(value);
        })
        .catch((err) => {
          if (active) setError(err instanceof Error ? err.message : "Failed to load");
        })
        .finally(() => {
          if (active) setLoading(false);
        });
    };

    load(true);
    const timer = window.setInterval(() => load(false), 5000);

    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, deps);

  return { data, loading, error };
}

export function useStatsOverview(filters: DashboardFilters) {
  return useAsyncState<StatsOverview | null>(
    () => getStatsOverview(filters),
    [JSON.stringify(filters)],
    null
  );
}

export function useStatsUsage(filters: DashboardFilters, granularity = "day") {
  return useAsyncState<UsagePoint[]>(
    () => getStatsUsage(filters, granularity),
    [JSON.stringify(filters), granularity],
    []
  );
}

export function useStatsModels(filters: DashboardFilters) {
  return useAsyncState<ModelStat[]>(
    () => getStatsModels(filters),
    [JSON.stringify(filters)],
    []
  );
}

export function useStatsPlatforms(filters: DashboardFilters) {
  return useAsyncState<PlatformStat[]>(
    () => getStatsPlatforms(filters),
    [JSON.stringify(filters)],
    []
  );
}

export function useStatsActivityHours(filters: DashboardFilters) {
  return useAsyncState<ActivityHour[]>(
    () => getStatsActivityHours(filters),
    [JSON.stringify(filters)],
    []
  );
}

export function useStatsKeywords(filters: DashboardFilters, role = "user") {
  return useAsyncState<KeywordStat[]>(
    () => getStatsKeywords(filters, role),
    [JSON.stringify(filters), role],
    []
  );
}

export function useStatsHighlights(filters: DashboardFilters) {
  return useAsyncState<StatHighlights | null>(
    () => getStatsHighlights(filters),
    [JSON.stringify(filters)],
    null
  );
}
