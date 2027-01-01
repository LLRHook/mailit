import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { QueryProvider } from "@/lib/query-provider";
import { renderWithProviders } from "@/test/test-utils";
import DashboardHome from "../dashboard/page";
import MetricsPage from "../metrics/page";

const { get, chartImport } = vi.hoisted(() => ({
  get: vi.fn(),
  chartImport: vi.fn(),
}));

vi.mock("@/lib/api", () => ({ default: { get } }));
vi.mock("recharts", async (importOriginal) => {
  chartImport();
  return importOriginal<typeof import("recharts")>();
});

const totals = { sent: 42, delivery_rate: 98.5, open_rate: 35.2, bounce_rate: 1.5 };
const point = {
  date: "Mar 1", sent: 42, delivered: 39, opened: 23, clicked: 8, failed: 2, bounced: 1, complained: 3,
};

describe("Dashboard loading", () => {
  beforeEach(() => { get.mockReset(); });

  it("shows all four metrics while the independent usage request is still pending", async () => {
    get.mockImplementation((url: string) =>
      url === "/settings/usage" ? new Promise(() => {}) : Promise.resolve({ data: { totals } }),
    );
    renderWithProviders(<DashboardHome />);
    expect(await screen.findByText("42")).toBeInTheDocument();
    for (const rate of ["98.5%", "35.2%", "1.5%"]) {
      expect(screen.getByText(rate)).toBeInTheDocument();
    }
    expect(get).toHaveBeenCalledTimes(2);
  });

  it("does not claim an empty period while metrics are pending", () => {
    get.mockReturnValue(new Promise(() => {}));
    renderWithProviders(<MetricsPage />);
    expect(screen.queryByText("No metrics yet")).not.toBeInTheDocument();
  });

  it("keeps the chart library out of an empty visit", async () => {
    get.mockResolvedValue({ data: { totals: { ...totals, sent: 0 }, data: [] } });
    renderWithProviders(<MetricsPage />);
    await screen.findByText("0");
    expect(screen.getByText("No metrics yet")).toBeInTheDocument();
    expect(chartImport).not.toHaveBeenCalled();
  });

  it("cancels an obsolete period and renders a table without importing charts", async () => {
    get.mockReturnValueOnce(new Promise(() => {}))
      .mockResolvedValueOnce({ data: { totals, data: [point] } });
    renderWithProviders(<MetricsPage />);
    const signal = get.mock.calls[0][1].signal;
    fireEvent.click(screen.getByRole("button", { name: "Table" }));
    fireEvent.click(screen.getByRole("button", { name: "Last 30 Days" }));
    expect(signal.aborted).toBe(true);
    expect(get.mock.calls[1][0]).toBe("/metrics?period=30d");
    const table = within(await screen.findByRole("table"));
    expect(table.getByRole("rowheader", { name: "Mar 1" })).toBeInTheDocument();
    expect(table.getByRole("columnheader", { name: "Complaints" })).toBeInTheDocument();
    expect(table.getByRole("cell", { name: "3" })).toBeInTheDocument();
    expect(chartImport).not.toHaveBeenCalled();
    expect(get).toHaveBeenCalledTimes(2);
  });

  it("reuses the fresh seven-day response on drill-down and return from 24h", async () => {
    get.mockImplementation((url: string) => Promise.resolve({
      data: { totals: { ...totals, sent: url.endsWith("24h") ? 6 : 42 }, data: [] },
    }));
    const { rerender } = render(<QueryProvider><DashboardHome /></QueryProvider>);
    await screen.findByText("42");
    expect(screen.getByRole("link", { name: "View metrics" })).toHaveAttribute("href", "/metrics");
    rerender(<QueryProvider><MetricsPage /></QueryProvider>);
    expect(screen.getByText("42")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Last 24 Hours" }));
    await screen.findByText("6");
    fireEvent.click(screen.getByRole("button", { name: "Last 7 Days" }));
    expect(screen.getByText("42")).toBeInTheDocument();
    expect(get.mock.calls.map(([url]) => url)).toEqual([
      "/metrics?period=7d", "/settings/usage", "/metrics?period=24h",
    ]);
  });

  it("distinguishes failure from zero, retries, and keeps prior totals when refresh fails", async () => {
    get.mockRejectedValueOnce(new Error("offline"))
      .mockResolvedValueOnce({ data: { totals, data: [] } })
      .mockRejectedValueOnce(new Error("offline"));
    renderWithProviders(<MetricsPage />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Couldn’t load metrics");
    expect(screen.queryByText("0.0%")).not.toBeInTheDocument();
    expect(screen.queryByText("No metrics yet")).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    await screen.findByText("42");
    fireEvent.click(screen.getByRole("button", { name: "Refresh metrics" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Showing the last available values");
    expect(screen.getByText("42")).toBeInTheDocument();
  });
});
