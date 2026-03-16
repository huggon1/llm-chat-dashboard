import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import type { ActivityHour } from "../../types/stats";

export function ActivityHoursChart({ data }: { data: ActivityHour[] }) {
  const chartData = data.map((item) => ({
    ...item,
    label: `${item.hour.toString().padStart(2, "0")}:00`,
  }));

  return (
    <div className="rounded-[28px] border border-stone-200 bg-white p-5 shadow-sm">
      <h3 className="text-sm font-semibold uppercase tracking-[0.2em] text-stone-500">
        Activity hours
      </h3>
      <div className="mt-4 h-72">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={chartData}>
            <defs>
              <linearGradient id="activityHoursFill" x1="0" x2="0" y1="0" y2="1">
                <stop offset="5%" stopColor="#0f766e" stopOpacity={0.45} />
                <stop offset="95%" stopColor="#0f766e" stopOpacity={0.04} />
              </linearGradient>
            </defs>
            <CartesianGrid stroke="#f5f5f4" vertical={false} />
            <XAxis dataKey="label" tick={{ fontSize: 11 }} minTickGap={18} />
            <YAxis tick={{ fontSize: 12 }} />
            <Tooltip />
            <Area
              type="monotone"
              dataKey="count"
              stroke="#0f766e"
              fill="url(#activityHoursFill)"
              strokeWidth={2}
              isAnimationActive={false}
            />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}
