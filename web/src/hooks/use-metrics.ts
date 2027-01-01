import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";

export const periods = {
  "24h": "Last 24 Hours",
  "7d": "Last 7 Days",
  "30d": "Last 30 Days",
} as const;

export type Period = keyof typeof periods;

export interface MetricCounts {
  sent: number;
  delivered: number;
  bounced: number;
  failed: number;
  opened: number;
  clicked: number;
  complained: number;
}

export interface MetricsPoint extends MetricCounts {
  date: string;
  period_start?: string;
}

// A rolling 24-hour view can include two buckets with the same clock label.
// Older servers only return the formatted label.
export function metricLabel(point: MetricsPoint, period: Period) {
  if (period !== "24h" || !point.period_start) return point.date;
  const start = new Date(point.period_start);
  if (Number.isNaN(start.getTime())) return point.date;
  return start.toISOString().slice(5, 16).replace("T", " ");
}

export interface MetricsTotals extends MetricCounts {
  delivery_rate: number;
  open_rate: number;
  bounce_rate: number;
}

interface MetricsResponse {
  period: Period;
  from: string;
  to: string;
  totals: MetricsTotals;
  data: MetricsPoint[];
}

export function useMetrics(period: Period) {
  return useQuery({
    queryKey: ["metrics", period],
    queryFn: async ({ signal }) =>
      (await api.get<MetricsResponse>(`/metrics?period=${period}`, { signal })).data,
  });
}


const hourMs = 60 * 60 * 1000;

// The local calendar can differ from UTC. Never infer a year from "Jan 2".
export function metricDay(point: MetricsPoint) {
  if (!point.period_start) return;
  const start = Date.parse(point.period_start);
  if (Number.isFinite(start) && start % (24 * hourMs) === 0) {
    return new Date(start).toISOString().slice(0, 10);
  }
}

interface DayResponse extends Omit<MetricsResponse, "period"> {
  period: "day";
}

function isHourly(day: string, body: DayResponse) {
  const start = Date.parse(day + "T00:00:00Z");
  if (body.period !== "day" || Date.parse(body.from) !== start ||
      Date.parse(body.to) !== start + 24 * hourMs || !Array.isArray(body.data)) return false;

  const hours = new Set<number>();
  for (const point of body.data) {
    const hour = (Date.parse(point.period_start ?? "") - start) / hourMs;
    for (const key of ["sent", "delivered", "bounced", "failed", "opened", "clicked", "complained"] as const) {
      if (!Number.isSafeInteger(point[key]) || point[key] < 0) return false;
    }
    if (!Number.isInteger(hour) || hour < 0 || hour >= 24 || hours.has(hour)) return false;
    hours.add(hour);
  }
  return true;
}

// Older servers can ignore the day parameter and return a week of daily rows.
// Keep those results out of the hourly view and its cache.
export function useMetricDay(day: string) {
  return useQuery({
    queryKey: ["metrics", "day", day],
    queryFn: async ({ signal }) => {
      const { data } = await api.get<DayResponse>(`/metrics?day=${day}`, { signal });
      if (!isHourly(day, data)) throw new Error("Incompatible hourly metrics");
      return data.data.slice().sort((a, b) => Date.parse(a.period_start!) - Date.parse(b.period_start!));
    },
    retry: false,
  });
}
