import { apiFetch } from "./client";
import type { StatsOverview, UsagePoint, ModelStat } from "../types/stats";

export function getStatsOverview(): Promise<StatsOverview> {
  return apiFetch("/stats/overview");
}

export function getStatsUsage(from?: string, to?: string): Promise<UsagePoint[]> {
  const params = new URLSearchParams();
  if (from) params.set("from", from);
  if (to) params.set("to", to);
  const qs = params.toString();
  return apiFetch(`/stats/usage${qs ? `?${qs}` : ""}`);
}

export function getStatsModels(): Promise<ModelStat[]> {
  return apiFetch("/stats/models");
}
