import { useState, useEffect } from "react";
import { getStatsOverview, getStatsUsage, getStatsModels } from "../api/stats";
import type { StatsOverview, UsagePoint, ModelStat } from "../types/stats";

export function useStatsOverview() {
  const [data, setData] = useState<StatsOverview | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getStatsOverview()
      .then(setData)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  return { data, loading };
}

export function useStatsUsage(from?: string, to?: string) {
  const [data, setData] = useState<UsagePoint[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getStatsUsage(from, to)
      .then(setData)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [from, to]);

  return { data, loading };
}

export function useStatsModels() {
  const [data, setData] = useState<ModelStat[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getStatsModels()
      .then(setData)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  return { data, loading };
}
