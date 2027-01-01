import { useState } from "react";
import { Clock3Icon, RefreshCwIcon } from "lucide-react";
import { useMetricDay, type MetricCounts, type MetricsPoint } from "@/hooks/use-metrics";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { ReadError } from "@/components/shared/metrics-summary";

const measures = {
  failed: "Failures",
  bounced: "Bounces",
  complained: "Complaints",
  sent: "Sent",
  delivered: "Delivered",
  opened: "Opens",
  clicked: "Clicks",
} as const;

type Measure = keyof MetricCounts;

interface Props {
  day: string;
  daily: MetricsPoint;
  initial: Measure;
}

function hour(point: MetricsPoint) {
  return new Date(point.period_start!).toISOString().slice(11, 16);
}

function HourlyDetail({ day, daily, initial }: Props) {
  const [measure, setMeasure] = useState<Measure>(initial);
  const { data = [], isFetching, isPending, isError, refetch } = useMetricDay(day);
  const total = data.reduce((sum, row) => sum + row[measure], 0);
  const peak = Math.max(0, ...data.map((row) => row[measure]));
  const peaks = peak ? data.filter((row) => row[measure] === peak) : [];
  const name = measures[measure];

  return (
    <>
      <div className="flex items-center gap-2">
        <label className="sr-only" htmlFor="hourly-measure">Hourly metric</label>
        <select id="hourly-measure" value={measure} onChange={(e) => setMeasure(e.target.value as Measure)}
          className="h-10 min-w-0 flex-1 rounded-md border bg-background px-3 text-sm font-medium">
          {Object.entries(measures).map(([value, label]) => (
            <option key={value} value={value}>{label}</option>
          ))}
        </select>
        <Button size="icon" variant="outline" aria-label="Refresh hours" disabled={isFetching}
          onClick={() => refetch()}>
          <RefreshCwIcon className={isFetching ? "motion-safe:animate-spin" : ""} />
        </Button>
      </div>

      {isPending && <p role="status">Loading hours…</p>}
      {isError && <ReadError label="hourly metrics" retry={() => refetch()} stale={data.length > 0} />}
      {!isPending && !isError && data.length === 0 && (
        <p role="status" className="rounded-md bg-muted p-4 text-sm">
          No hourly records for this date. The daily total may still include activity.
        </p>
      )}
      {data.length > 0 && (
        <div className="space-y-3 tabular-nums" aria-busy={isFetching}>
          <div role="status" className="space-y-1 rounded-lg bg-muted/70 p-3 text-sm">
            <p className="font-semibold">
              {peak === 0
                ? `${name} · 0 in recorded hours`
                : `${name} peaked at ${peak.toLocaleString()} · ${hour(peaks[0])} UTC${peaks.length > 1 ? ` (first of ${peaks.length} ties)` : ""}`}
            </p>
            <p>{data.length} of 24 hours recorded · {total.toLocaleString()} total</p>
            {total !== daily[measure] && (
              <p className="mt-2 border-l-2 border-amber-500 pl-2">
                The daily row shows {daily[measure].toLocaleString()}. The two views can update at different times.
              </p>
            )}
          </div>
          <table className="w-full text-sm">
            <caption className="sr-only">{name} by recorded hour, {day} UTC</caption>
            <thead>
              <tr className="text-muted-foreground">
                <th scope="col" className="pb-2 text-left font-medium">UTC</th>
                <th scope="col" className="pb-2 text-right font-medium">{name}</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {data.map((row) => (
                <tr key={row.period_start}>
                  <th scope="row" className="w-14 py-2 text-left font-medium">{hour(row)}</th>
                  <td className="pl-2">
                    <div className="flex items-center justify-between gap-2">
                      <div className="h-2 flex-1 overflow-hidden rounded-full bg-muted" aria-hidden="true">
                        <div style={{ width: `${peak ? (100 * row[measure]) / peak : 0}%` }}
                          className={row[measure] === peak ? "h-full bg-primary" : "h-full bg-primary/50"} />
                      </div>
                      <span className="min-w-10 text-right">{row[measure].toLocaleString()}</span>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}

export function MetricHours(props: Props) {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button size="sm" variant="outline" className="mt-1 flex gap-1"
          aria-label={`View hours for ${props.day} UTC`}>
          <Clock3Icon aria-hidden="true" /> Hours
        </Button>
      </DialogTrigger>
      <DialogContent className="max-h-[88dvh] overflow-y-auto p-4 sm:p-6">
        <div className="space-y-1 pr-5">
          <DialogTitle className="leading-snug">{props.day} UTC</DialogTitle>
          <DialogDescription>Only recorded hours appear. Missing hours have unknown counts.</DialogDescription>
        </div>
        <HourlyDetail {...props} />
      </DialogContent>
    </Dialog>
  );
}
