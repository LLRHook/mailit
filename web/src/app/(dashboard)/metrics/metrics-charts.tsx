import { useState } from "react";
import { Area, AreaChart, Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts";
import type { MetricsPoint, MetricsTotals } from "@/hooks/use-metrics";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ChartContainer, ChartTooltip, ChartTooltipContent } from "@/components/ui/chart";

const trends = {
  sent: { label: "Emails Sent", color: "var(--chart-1)" },
  opened: { label: "Opens", color: "var(--chart-2)" },
  clicked: { label: "Clicks", color: "var(--chart-3)" },
  complained: { label: "Complaints", color: "#fbbf24" },
};

const delivery = {
  delivered: { label: "Delivered", color: "var(--chart-1)" },
  bounced: { label: "Bounced", color: "#fbbf24" },
  failed: { label: "Failed", color: "#fb7185" },
};

export default function MetricsCharts({ data, totals }: { data: MetricsPoint[]; totals: MetricsTotals }) {
  const [metric, setMetric] = useState<keyof typeof trends>("sent");
  return (
    <div className="grid gap-4 xl:grid-cols-2">
      <Card className="min-w-0 gap-4">
        <CardHeader className="flex flex-wrap items-center justify-between gap-3">
          <CardTitle>Activity trend</CardTitle>
          <select
            aria-label="Trend metric"
            value={metric}
            onChange={(event) => setMetric(event.target.value as keyof typeof trends)}
            className="rounded-md border bg-card px-3 py-1.5 text-sm"
          >
            {Object.entries(trends).map(([key, { label }]) => (
              <option key={key} value={key}>{label}</option>
            ))}
          </select>
        </CardHeader>
        <CardContent>
          <p className="mb-4 text-sm text-muted-foreground">
            <strong className="mr-2 text-lg text-foreground tabular-nums">{totals[metric].toLocaleString()}</strong>
            {trends[metric].label.toLowerCase()}
          </p>
          <ChartContainer config={trends} className="h-64 w-full">
            <AreaChart data={data} margin={{ right: 12, left: 0 }}>
              <CartesianGrid strokeDasharray="3 3" vertical={false} />
              <XAxis dataKey="date" tickLine={false} axisLine={false} />
              <YAxis tickLine={false} axisLine={false} allowDecimals={false} width={48} />
              <ChartTooltip content={<ChartTooltipContent />} />
              <Area type="linear" dataKey={metric} stroke={trends[metric].color}
                fill={trends[metric].color} fillOpacity={0.15} strokeWidth={2}
                dot={data.length === 1} isAnimationActive={false} />
            </AreaChart>
          </ChartContainer>
        </CardContent>
      </Card>

      <Card className="min-w-0 gap-4">
        <CardHeader className="flex min-h-9 items-center">
          <CardTitle>Delivery Breakdown</CardTitle>
        </CardHeader>
        <CardContent>
          <ul className="mb-4 flex min-h-7 flex-wrap items-center gap-x-4 gap-y-1 text-xs">
            {Object.entries(delivery).map(([key, { label, color }]) => (
              <li key={key} className="flex items-center gap-1.5">
                <span className="size-2 rounded-full" style={{ backgroundColor: color }} />
                {label} <strong className="tabular-nums">{totals[key as keyof typeof delivery].toLocaleString()}</strong>
              </li>
            ))}
          </ul>
          <ChartContainer config={delivery} className="h-64 w-full">
            <BarChart data={data}>
              <CartesianGrid strokeDasharray="3 3" vertical={false} />
              <XAxis dataKey="date" tickLine={false} axisLine={false} />
              <YAxis tickLine={false} axisLine={false} allowDecimals={false} width={48} />
              <ChartTooltip content={<ChartTooltipContent />} />
              {Object.entries(delivery).map(([key, { color }]) => (
                <Bar key={key} dataKey={key} fill={color} radius={[3, 3, 0, 0]} isAnimationActive={false} />
              ))}
            </BarChart>
          </ChartContainer>
        </CardContent>
      </Card>
    </div>
  );
}
