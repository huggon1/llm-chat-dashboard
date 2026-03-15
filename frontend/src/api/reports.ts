import { apiFetch } from "./client";
import type { AnalysisReport, GenerateReportRequest } from "../types/report";

export function listReports(): Promise<AnalysisReport[]> {
  return apiFetch("/reports");
}

export function getReport(id: number): Promise<AnalysisReport> {
  return apiFetch(`/reports/${id}`);
}

export function generateReport(request: GenerateReportRequest): Promise<AnalysisReport> {
  return apiFetch("/reports/generate", {
    method: "POST",
    body: JSON.stringify(request),
  });
}

export function getReportMarkdownUrl(id: number): string {
  return `/api/reports/${id}/markdown`;
}
