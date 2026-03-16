import { apiFetch } from "./client";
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

function buildParams(filters: DashboardFilters = {}, extra?: Record<string, string>) {
  const params = new URLSearchParams();
  Object.entries(filters).forEach(([key, value]) => {
    if (value === undefined || value === "" || value === null) return;
    if (key === "query") {
      params.set("q", String(value));
      return;
    }
    if (key === "minMessages") {
      params.set("min_messages", String(value));
      return;
    }
    params.set(key, String(value));
  });
  Object.entries(extra || {}).forEach(([key, value]) => {
    if (!value) return;
    params.set(key, value);
  });
  const qs = params.toString();
  return qs ? `?${qs}` : "";
}

export function getStatsOverview(filters?: DashboardFilters): Promise<StatsOverview> {
  return apiFetch(`/stats/overview${buildParams(filters)}`);
}

export function getStatsUsage(
  filters?: DashboardFilters,
  granularity = "day"
): Promise<UsagePoint[]> {
  return apiFetch(`/stats/usage${buildParams(filters, { granularity })}`);
}

export function getStatsModels(filters?: DashboardFilters): Promise<ModelStat[]> {
  return apiFetch(`/stats/models${buildParams(filters)}`);
}

export function getStatsPlatforms(filters?: DashboardFilters): Promise<PlatformStat[]> {
  return apiFetch(`/stats/platforms${buildParams(filters)}`);
}

export function getStatsActivityHours(filters?: DashboardFilters): Promise<ActivityHour[]> {
  return apiFetch(`/stats/activity-hours${buildParams(filters)}`);
}

export function getStatsKeywords(
  filters?: DashboardFilters,
  role = "user",
  limit = 12
): Promise<KeywordStat[]> {
  return apiFetch(`/stats/keywords${buildParams(filters, { role, limit: String(limit) })}`);
}

export function getStatsHighlights(filters?: DashboardFilters): Promise<StatHighlights> {
  return apiFetch(`/stats/highlights${buildParams(filters)}`);
}
