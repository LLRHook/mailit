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
