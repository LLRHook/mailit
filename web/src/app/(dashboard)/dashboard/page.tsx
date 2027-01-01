"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { UsersIcon, GlobeIcon, KeyIcon, WebhookIcon, ArrowRightIcon } from "lucide-react";
import api from "@/lib/api";
import { useMetrics } from "@/hooks/use-metrics";
import { PageHeader } from "@/components/shared/page-header";
import { MetricsSummary, ReadError } from "@/components/shared/metrics-summary";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

interface UsageResponse {
  emails_sent_today: number;
  emails_sent_month: number;
  contacts: number;
}

const quickLinks = [
  { title: "Domains", href: "/domains", icon: GlobeIcon, description: "Manage verified domains" },
  { title: "API Keys", href: "/api-keys", icon: KeyIcon, description: "Manage API access" },
  { title: "Audience", href: "/audience", icon: UsersIcon, description: "Contacts & segments" },
  { title: "Webhooks", href: "/webhooks", icon: WebhookIcon, description: "Event notifications" },
];

export default function DashboardHome() {
  const metrics = useMetrics("7d");
  const usage = useQuery<UsageResponse>({
    queryKey: ["settings-usage"],
    queryFn: () => api.get("/settings/usage").then((res) => res.data),
  });
  const usageStats = [
    { label: "Today", detail: "emails sent today", value: usage.data?.emails_sent_today },
    { label: "This Month", detail: "emails sent this month", value: usage.data?.emails_sent_month },
    { label: "Contacts", detail: "total contacts", value: usage.data?.contacts },
  ];

  return (
    <div className="mx-auto max-w-7xl space-y-6">
      <PageHeader title="Dashboard" description="Overview of your email sending activity" />
      <section className="space-y-3" aria-label="Email performance">
        <div className="flex items-center justify-between gap-2">
          <h2 className="font-semibold">Last 7 Days</h2>
          <Link href="/metrics" className="flex items-center gap-2 text-sm font-medium text-primary hover:underline">
            View metrics <ArrowRightIcon className="size-4" />
          </Link>
        </div>
        {metrics.isError && (
          <ReadError label="metrics" retry={() => metrics.refetch()} stale={!!metrics.data} />
        )}
        <MetricsSummary totals={metrics.data?.totals} loading={metrics.isPending} overview />
      </section>

      {usage.isError && (
        <ReadError label="usage" retry={() => usage.refetch()} stale={!!usage.data} />
      )}
      <div className="grid gap-4 lg:grid-cols-3" aria-busy={usage.isPending}>
        {usageStats.map(({ label, detail, value }) => (
          <Card key={label} className="gap-3">
            <CardHeader><CardTitle>{label}</CardTitle></CardHeader>
            <CardContent>
              <div className="text-3xl font-semibold tabular-nums">
                {usage.isPending ? <Skeleton className="h-9 w-24" /> : value?.toLocaleString() ?? "—"}
              </div>
              <p className="mt-1 text-sm text-muted-foreground">{detail}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Quick Links</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {quickLinks.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className="flex items-center gap-3 rounded-lg border border-border p-3 hover:bg-muted/50 transition-colors"
              >
                <div className="rounded-full bg-primary/10 p-2">
                  <link.icon className="h-4 w-4 text-primary" />
                </div>
                <div className="flex-1">
                  <p className="text-sm font-medium">{link.title}</p>
                  <p className="text-xs text-muted-foreground">{link.description}</p>
                </div>
                <ArrowRightIcon className="h-4 w-4 text-muted-foreground" />
              </Link>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
