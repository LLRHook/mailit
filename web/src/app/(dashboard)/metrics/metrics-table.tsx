import { useState } from "react";
import { MetricHours } from "./metric-hours";
import { metricDay, metricLabel, periods, type MetricsPoint, type Period } from "@/hooks/use-metrics";
import { Button } from "@/components/ui/button";

const columns = [
  ["sent", "Sent"], ["delivered", "Delivered"], ["bounced", "Bounced"],
  ["failed", "Failed"], ["opened", "Opens"], ["clicked", "Clicks"],
  ["complained", "Complaints"],
] as const;

const filters = [
  ["all", "All activity"],
  ["bounced", "Bounces"],
  ["failed", "Failures"],
  ["complained", "Complaints"],
] as const;
type Filter = (typeof filters)[number][0];

export function MetricsTable({ data, period }: { data: MetricsPoint[]; period: Period }) {
  const [filter, setFilter] = useState<Filter>("all");
  const timeLabel = period === "24h" ? "Hour (UTC)" : "Date (UTC)";
  const rows = filter === "all" ? data : data.filter((point) => point[filter] > 0);
  // Keep the selected metric next to its timestamp at every width.
  const ordered = filter === "all" ? columns : [
    ...columns.filter(([key]) => key === filter),
    ...columns.filter(([key]) => key !== filter),
  ];

  return (
    <div className="space-y-3">
      <div role="group" aria-label="Filter table" className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
        {filters.map(([key, label]) => (
          <Button key={key} size="sm" variant={key === filter ? "default" : "outline"}
            aria-pressed={key === filter} onClick={() => setFilter(key)}>
            {label}
          </Button>
        ))}
      </div>
      <p role="status" className="text-sm text-muted-foreground">
        {rows.length === 0
          ? "No matching activity. Choose All activity to see every row."
          : `Showing ${rows.length} of ${data.length} rows.${filter === "all" ? "" : " Summary cards cover the full period."}`}
      </p>
      {rows.length > 0 && (
        <div className="overflow-x-auto rounded-xl border" tabIndex={0} role="region" aria-label="Metrics table">
          <table className="block w-full text-sm tabular-nums lg:table lg:whitespace-nowrap lg:text-right" role="table">
            <caption className="sr-only">Email activity for {periods[period]}</caption>
            <thead className="sr-only bg-muted text-muted-foreground lg:not-sr-only lg:table-header-group">
              <tr>
                <th scope="col" className="sticky left-0 bg-muted p-3 text-left">
                  {timeLabel}
                </th>
                {ordered.map(([key, label]) => <th key={key} scope="col" className="p-3">{label}</th>)}
              </tr>
            </thead>
            <tbody role="rowgroup" className="block lg:table-row-group">
              {rows.map((point, index) => {
                const day = period === "24h" ? undefined : metricDay(point);
                return (
                  <tr key={point.period_start ?? index} role="row"
                    className="grid grid-cols-2 border-t first:border-t-0 hover:bg-muted/50 sm:grid-cols-4 lg:table-row lg:first:border-t">
                    <th scope="row" role="rowheader" className="bg-card p-3 text-left font-medium lg:sticky lg:left-0">
                      <span aria-hidden="true" className="block text-xs text-muted-foreground lg:hidden">{timeLabel}</span>
                      <span data-value>{metricLabel(point, period)}</span>
                      {day && <MetricHours day={day} daily={point} initial={filter === "all" ? "sent" : filter} />}
                    </th>
                    {ordered.map(([key, label]) => (
                      <td key={key} role="cell" className={key === filter ? "bg-primary/5 p-3 font-semibold" : "p-3"}>
                        <span aria-hidden="true" className="block text-xs text-muted-foreground lg:hidden">{label}</span>
                        <span data-value>{point[key].toLocaleString()}</span>
                      </td>
                    ))}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
