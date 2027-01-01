"use client";

import { lazy, Suspense, useState } from "react";
import { BarChart3Icon, RefreshCwIcon, TableIcon } from "lucide-react";
import { periods, useMetrics, metricLabel, type Period } from "@/hooks/use-metrics";
import { ErrorBoundary } from "@/components/shared/error-boundary";
import { MetricsSummary, ReadError } from "@/components/shared/metrics-summary";
import { PageHeader } from "@/components/shared/page-header";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { MetricsTable } from "./metrics-table";

const MetricsCharts = lazy(() => import("./metrics-charts"));

function LoadingDetails({ label }: { label: string }) {
  return (
    <div role="status" className="grid gap-4 xl:grid-cols-2">
      <span className="sr-only">{label}</span>
      <Skeleton className="h-96 rounded-xl" />
      <Skeleton className="hidden h-96 rounded-xl xl:block" />
    </div>
  );
}

export default function MetricsPage() {
  const [period, setPeriod] = useState<Period>("7d");
  const [view, setView] = useState<"charts" | "table">("charts");
  const metrics = useMetrics(period);
  const { data, isPending, isFetching, isError } = metrics;

  return (
    <div className="mx-auto max-w-7xl space-y-6">
      <PageHeader title="Metrics" description="Monitor your email performance">
        <Button variant="outline" size="icon" aria-label="Refresh metrics" disabled={isFetching}
          onClick={() => metrics.refetch()}>
          <RefreshCwIcon className={isFetching ? "motion-safe:animate-spin" : ""} />
        </Button>
      </PageHeader>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <div role="group" aria-label="Time period" className="flex rounded-lg border p-1">
          {(Object.keys(periods) as Period[]).map((key) => (
            <Button key={key} size="sm" variant={period === key ? "secondary" : "ghost"}
              aria-pressed={period === key} aria-label={periods[key]} onClick={() => setPeriod(key)}>
              {key}
            </Button>
          ))}
        </div>
        <div role="group" aria-label="Display" className="flex rounded-lg border p-1">
          <Button size="sm" variant={view === "charts" ? "secondary" : "ghost"}
            aria-pressed={view === "charts"} onClick={() => setView("charts")}>
            <BarChart3Icon /> Charts
          </Button>
          <Button size="sm" variant={view === "table" ? "secondary" : "ghost"}
            aria-pressed={view === "table"} onClick={() => setView("table")}>
            <TableIcon /> Table
          </Button>
        </div>
      </div>

      {isError && <ReadError label="metrics" retry={() => metrics.refetch()} stale={!!data} />}
      <MetricsSummary totals={data?.totals} loading={isPending} />

      {isPending && <LoadingDetails label={`Loading metrics for ${periods[period]}`} />}
      {data && (
        <section aria-label={periods[period]} aria-busy={isFetching} className="space-y-3">
          <h2 className="font-semibold">{periods[period]}</h2>
          {data.data.length === 0 ? (
            <Card className="items-center gap-2 px-4 py-16 text-center">
              <BarChart3Icon className="mb-2 size-9 text-muted-foreground" />
              <h3 className="text-lg font-semibold">No metrics yet</h3>
              <p className="text-sm text-muted-foreground">No activity in this period. Try a different time range.</p>
            </Card>
          ) : view === "table" ? (
            <MetricsTable data={data.data} period={period} />
          ) : (
            <ErrorBoundary fallback={() => <p role="alert">Charts couldn’t load. Switch to Table to see the figures.</p>}>
              <Suspense fallback={<LoadingDetails label="Loading charts" />}>
                <MetricsCharts
                  data={period === "24h"
                    ? data.data.map((point) => ({ ...point, date: metricLabel(point, period) }))
                    : data.data}
                  totals={data.totals}
                />
              </Suspense>
            </ErrorBoundary>
          )}
        </section>
      )}
    </div>
  );
}
