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
