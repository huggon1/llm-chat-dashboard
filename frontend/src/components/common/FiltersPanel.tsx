import type { ChangeEvent } from "react";
import type { DashboardFilters } from "../../types/stats";

interface Props {
  filters: DashboardFilters;
  onChange: (filters: DashboardFilters) => void;
  showQuery?: boolean;
}

export function FiltersPanel({ filters, onChange, showQuery = true }: Props) {
  const updateField =
    (field: keyof DashboardFilters) =>
    (event: ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
      const value = event.target.value;
      onChange({
        ...filters,
        [field]: field === "minMessages" ? Number(value || 0) : value,
      });
    };

  return (
    <div className="rounded-[28px] border border-stone-200 bg-white/80 p-5 shadow-sm backdrop-blur">
      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
        {showQuery && (
          <label className="text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
            Keyword
            <input
              value={filters.query || ""}
              onChange={updateField("query")}
              placeholder="Search titles and messages"
              className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm text-stone-900 outline-none transition focus:border-amber-400"
            />
          </label>
        )}
        <label className="text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
          Platform
          <select
            value={filters.platform || ""}
            onChange={updateField("platform")}
            className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm text-stone-900 outline-none transition focus:border-amber-400"
          >
            <option value="">All platforms</option>
            <option value="chatgpt">ChatGPT</option>
            <option value="claude">Claude</option>
            <option value="gemini">Gemini</option>
          </select>
        </label>
        <label className="text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
          Role
          <select
            value={filters.role || ""}
            onChange={updateField("role")}
            className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm text-stone-900 outline-none transition focus:border-amber-400"
          >
            <option value="">All roles</option>
            <option value="user">User</option>
            <option value="assistant">Assistant</option>
          </select>
        </label>
        <label className="text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
          Min messages
          <input
            type="number"
            min={0}
            value={filters.minMessages || ""}
            onChange={updateField("minMessages")}
            placeholder="0"
            className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm text-stone-900 outline-none transition focus:border-amber-400"
          />
        </label>
        <label className="text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
          From
          <input
            type="date"
            value={filters.from || ""}
            onChange={updateField("from")}
            className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm text-stone-900 outline-none transition focus:border-amber-400"
          />
        </label>
        <label className="text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
          To
          <input
            type="date"
            value={filters.to || ""}
            onChange={updateField("to")}
            className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm text-stone-900 outline-none transition focus:border-amber-400"
          />
        </label>
        <label className="text-xs font-semibold uppercase tracking-[0.2em] text-stone-500">
          Model
          <input
            value={filters.model || ""}
            onChange={updateField("model")}
            placeholder="e.g. gpt-5.4"
            className="mt-2 w-full rounded-2xl border border-stone-200 bg-stone-50 px-4 py-3 text-sm text-stone-900 outline-none transition focus:border-amber-400"
          />
        </label>
      </div>
    </div>
  );
}
