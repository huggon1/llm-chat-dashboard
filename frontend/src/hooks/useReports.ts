import { useCallback, useEffect, useState } from "react";
import { generateReport, getReport, listReports } from "../api/reports";
import type { AnalysisReport, GenerateReportRequest } from "../types/report";

export function useReports() {
  const [reports, setReports] = useState<AnalysisReport[]>([]);
  const [activeReport, setActiveReport] = useState<AnalysisReport | null>(null);
  const [loading, setLoading] = useState(true);
  const [generating, setGenerating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const nextReports = await listReports();
      setReports(nextReports);
      if (!activeReport && nextReports.length > 0) {
        setActiveReport(nextReports[0]);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load reports");
    } finally {
      setLoading(false);
    }
  }, [activeReport]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  const selectReport = useCallback(async (id: number) => {
    setLoading(true);
    try {
      const report = await getReport(id);
      setActiveReport(report);
    } finally {
      setLoading(false);
    }
  }, []);

  const createReport = useCallback(async (request: GenerateReportRequest) => {
    setGenerating(true);
    setError(null);
    try {
      const report = await generateReport(request);
      setActiveReport(report);
      const nextReports = await listReports();
      setReports(nextReports);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to generate report");
    } finally {
      setGenerating(false);
    }
  }, []);

  return {
    reports,
    activeReport,
    loading,
    generating,
    error,
    refresh,
    selectReport,
    createReport,
  };
}
