import { AlertTriangleIcon, EyeIcon, MailIcon, SendIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import type { MetricsTotals } from "@/hooks/use-metrics";

export function ReadError({ label, retry, stale }: {
  label: string;
  retry: () => void;
  stale: boolean;
}) {
  return (
    <div role="alert" className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-500/30 bg-amber-500/5 px-4 py-3 text-sm">
      <span>
        {stale ? `Couldn’t refresh ${label}. Showing the last available values.` : `Couldn’t load ${label}.`}
      </span>
      <Button variant="outline" size="sm" onClick={retry}>Retry</Button>
    </div>
  );
}

function rate(value: number | undefined) {
  return value == null ? undefined : `${value.toFixed(1)}%`;
}

export function MetricsSummary({ totals, loading, overview = false }: {
  totals?: MetricsTotals;
  loading: boolean;
  overview?: boolean;
}) {
  const stats = [
    { label: overview ? "Emails Sent (7d)" : "Emails Sent", value: totals?.sent.toLocaleString(), icon: MailIcon },
    { label: "Delivery Rate", value: rate(totals?.delivery_rate), icon: SendIcon },
    { label: "Open Rate", value: rate(totals?.open_rate), icon: EyeIcon },
    { label: "Bounce Rate", value: rate(totals?.bounce_rate), icon: AlertTriangleIcon },
  ];

  return (
    <dl aria-label="Performance summary" aria-busy={loading}
      className="grid grid-cols-2 gap-px overflow-hidden rounded-xl border bg-border xl:grid-cols-4">
      {stats.map(({ label, value, icon: Icon }) => (
        <div key={label} className="min-w-0 bg-card p-4 sm:p-5">
          <dt className="flex items-center justify-between gap-1 text-sm text-muted-foreground">
            {label}
            <Icon aria-hidden className="hidden size-4 text-primary sm:block" />
          </dt>
          <dd className="mt-2 text-2xl font-semibold tracking-tight tabular-nums wrap-anywhere sm:text-3xl">
            {loading ? <Skeleton className="h-8 w-20 sm:h-9" /> : value ?? "—"}
          </dd>
        </div>
      ))}
    </dl>
  );
}
