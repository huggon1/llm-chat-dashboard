import { useState } from "react";
import { Link } from "react-router-dom";
import { getReportMarkdownUrl } from "../api/reports";
import { FiltersPanel } from "../components/common/FiltersPanel";
import { LoadingSpinner } from "../components/common/LoadingSpinner";
import { useReports } from "../hooks/useReports";
import type { DashboardFilters } from "../types/stats";

function formatDelta(value: number, noun: string) {
  if (value === 0) return `No change ${noun}`;
  return `${value > 0 ? "+" : ""}${value} ${noun}`;
}

function renderTextBlock(title: string, value: string) {
  return (
    <section>
      <h3 className="font-semibold text-stone-950">{title}</h3>
      <pre className="mt-2 whitespace-pre-wrap rounded-2xl bg-stone-50 p-4 text-sm">
        {value}
      </pre>
    </section>
  );
}

export function ReportsPage() {
  const [periodType, setPeriodType] = useState("weekly");
  const [filters, setFilters] = useState<DashboardFilters>({});
  const { reports, activeReport, loading, generating, error, selectReport, createReport } = useReports();

  return (
    <div className="grid gap-6 xl:grid-cols-[0.9fr_1.1fr]">
      <div className="space-y-6">
        <section className="rounded-[28px] border border-stone-200 bg-white p-6 shadow-sm">
          <p className="text-xs font-semibold uppercase tracking-[0.24em] text-stone-500">
            Report generator
          </p>
          <h1 className="mt-2 text-3xl font-semibold text-stone-950">Activity reports</h1>
          <p className="mt-3 text-sm leading-6 text-stone-600">
            Generate a persisted report from activity-time data, compare it with the previous
            window, and keep evidence threads attached to each run.
          </p>

          <label className="mt-6 block text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
            Period type
            <select
              value={periodType}
              onChange={(event) => setPeriodType(event.target.value)}
              className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm"
            >
              <option value="weekly">Weekly</option>
              <option value="monthly">Monthly</option>
            </select>
          </label>
          <p className="mt-3 text-sm text-stone-500">
            Leave dates empty to use the default rolling {periodType === "weekly" ? "7" : "30"}{" "}
            day window.
          </p>

          <div className="mt-5">
            <FiltersPanel filters={filters} onChange={setFilters} />
          </div>

          <button
            type="button"
            onClick={() =>
              void createReport({
                periodType,
                from: filters.from || "",
                to: filters.to || "",
                query: filters.query || "",
                platform: filters.platform || "",
                model: filters.model || "",
                role: filters.role || "",
                minMessages: filters.minMessages || 0,
              })
            }
            className="mt-5 rounded-full bg-stone-950 px-5 py-3 text-sm font-semibold text-white transition hover:bg-stone-800"
          >
            {generating ? "Generating..." : "Generate report"}
          </button>
          {error ? <p className="mt-3 text-sm text-red-500">{error}</p> : null}
        </section>

        <section className="rounded-[28px] border border-stone-200 bg-white p-6 shadow-sm">
          <p className="text-xs font-semibold uppercase tracking-[0.24em] text-stone-500">
            Saved reports
          </p>
          <div className="mt-4 space-y-3">
            {reports.map((report) => (
              <button
                key={report.id}
                type="button"
                onClick={() => void selectReport(report.id)}
                className={`w-full rounded-2xl border px-4 py-4 text-left transition ${
                  activeReport?.id === report.id
                    ? "border-amber-300 bg-amber-50"
                    : "border-stone-200 bg-stone-50 hover:bg-white"
                }`}
              >
                <div className="flex items-center justify-between gap-3">
                  <div className="text-sm font-semibold text-stone-900">{report.title}</div>
                  <span className="rounded-full bg-white px-3 py-1 text-[11px] font-semibold uppercase tracking-[0.2em] text-stone-500">
                    v{report.version}
                  </span>
                </div>
                <div className="mt-1 text-xs text-stone-500">
                  {report.fromDate.slice(0, 10)} to {report.toDate.slice(0, 10)} ·{" "}
                  {report.platformScope}
                </div>
                <div className="mt-2 text-xs text-stone-600">
                  {report.metrics.totalConversations} conversations · {report.metrics.totalMessages}{" "}
                  messages
                </div>
              </button>
            ))}
          </div>
        </section>
      </div>

      <section className="rounded-[28px] border border-stone-200 bg-white p-6 shadow-sm">
        {loading ? <LoadingSpinner /> : null}
        {activeReport ? (
          <div>
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <p className="text-xs font-semibold uppercase tracking-[0.24em] text-stone-500">
                  Report preview
                </p>
                <h2 className="mt-2 text-2xl font-semibold text-stone-950">{activeReport.title}</h2>
                <p className="mt-2 text-sm text-stone-500">
                  {activeReport.filters.from} to {activeReport.filters.to} · previous window{" "}
                  {activeReport.comparison.previousFromDate.slice(0, 10)} to{" "}
                  {activeReport.comparison.previousToDate.slice(0, 10)}
                </p>
              </div>
              <a
                href={getReportMarkdownUrl(activeReport.id)}
                className="rounded-full border border-stone-300 px-4 py-2 text-sm font-semibold text-stone-700 no-underline transition hover:bg-stone-50"
              >
                Download Markdown
              </a>
            </div>

            <div className="mt-6 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
              <div className="rounded-2xl border border-stone-200 bg-stone-50 p-4">
                <div className="text-xs font-semibold uppercase tracking-[0.16em] text-stone-500">
                  Conversations
                </div>
                <div className="mt-2 text-2xl font-semibold text-stone-950">
                  {activeReport.metrics.totalConversations}
                </div>
                <div className="mt-1 text-xs text-stone-500">
                  {formatDelta(activeReport.comparison.conversationDelta, "vs previous window")}
                </div>
              </div>
              <div className="rounded-2xl border border-stone-200 bg-stone-50 p-4">
                <div className="text-xs font-semibold uppercase tracking-[0.16em] text-stone-500">
                  Messages
                </div>
                <div className="mt-2 text-2xl font-semibold text-stone-950">
                  {activeReport.metrics.totalMessages}
                </div>
                <div className="mt-1 text-xs text-stone-500">
                  {formatDelta(activeReport.comparison.messageDelta, "vs previous window")}
                </div>
              </div>
              <div className="rounded-2xl border border-stone-200 bg-stone-50 p-4">
                <div className="text-xs font-semibold uppercase tracking-[0.16em] text-stone-500">
                  Top platform
                </div>
                <div className="mt-2 text-lg font-semibold text-stone-950">
                  {activeReport.metrics.topPlatform || "n/a"}
                </div>
                <div className="mt-1 text-xs text-stone-500">
                  {activeReport.metrics.topPlatformCount} active conversations
                </div>
              </div>
              <div className="rounded-2xl border border-stone-200 bg-stone-50 p-4">
                <div className="text-xs font-semibold uppercase tracking-[0.16em] text-stone-500">
                  Top keyword
                </div>
                <div className="mt-2 text-lg font-semibold text-stone-950">
                  {activeReport.metrics.topKeyword || "n/a"}
                </div>
                <div className="mt-1 text-xs text-stone-500">
                  {activeReport.metrics.topKeywordCount} mentions
                </div>
              </div>
            </div>

            <div className="mt-6 space-y-5 text-sm leading-7 text-stone-700">
              <section>
                <h3 className="font-semibold text-stone-950">Summary</h3>
                <p className="mt-2">{activeReport.summary}</p>
              </section>

              <section>
                <h3 className="font-semibold text-stone-950">Filter scope</h3>
                <div className="mt-2 flex flex-wrap gap-2">
                  <span className="rounded-full bg-stone-100 px-3 py-1 text-xs text-stone-700">
                    Query: {activeReport.filters.query || "all"}
                  </span>
                  <span className="rounded-full bg-stone-100 px-3 py-1 text-xs text-stone-700">
                    Platform: {activeReport.filters.platform || "all"}
                  </span>
                  <span className="rounded-full bg-stone-100 px-3 py-1 text-xs text-stone-700">
                    Model: {activeReport.filters.model || "all"}
                  </span>
                  <span className="rounded-full bg-stone-100 px-3 py-1 text-xs text-stone-700">
                    Role: {activeReport.filters.role || "all"}
                  </span>
                  <span className="rounded-full bg-stone-100 px-3 py-1 text-xs text-stone-700">
                    Min messages: {activeReport.filters.minMessages}
                  </span>
                </div>
              </section>

              <section>
                <h3 className="font-semibold text-stone-950">Evidence conversations</h3>
                <div className="mt-3 space-y-3">
                  {activeReport.evidence.length === 0 ? (
                    <div className="rounded-2xl border border-dashed border-stone-200 px-4 py-5 text-sm text-stone-400">
                      No evidence conversations in this window.
                    </div>
                  ) : (
                    activeReport.evidence.map((item) => (
                      <Link
                        key={item.conversationId}
                        to={`/conversations/${item.conversationId}`}
                        className="block rounded-2xl border border-stone-200 bg-stone-50 px-4 py-4 text-inherit no-underline transition hover:bg-white"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-3">
                          <div className="text-sm font-semibold text-stone-900">{item.title}</div>
                          <div className="text-xs text-stone-500">
                            {item.platform} · {item.model || "unknown"}
                          </div>
                        </div>
                        <div className="mt-2 text-xs text-stone-500">
                          {item.messageCount} messages · last activity{" "}
                          {new Date(item.lastActivity).toLocaleString()}
                        </div>
                        <p className="mt-2 text-sm text-stone-700">{item.why}</p>
                      </Link>
                    ))
                  )}
                </div>
              </section>

              {renderTextBlock("Likely blockers", activeReport.blockers)}
              {renderTextBlock("Recommendations", activeReport.recommendations)}
              {renderTextBlock("Prompt templates", activeReport.promptTemplates)}
              {renderTextBlock("Background preset ideas", activeReport.backgroundPresets)}
            </div>
          </div>
        ) : (
          <div className="flex h-full items-center justify-center text-sm text-stone-400">
            Generate or select a report to preview it here.
          </div>
        )}
      </section>
    </div>
  );
}
