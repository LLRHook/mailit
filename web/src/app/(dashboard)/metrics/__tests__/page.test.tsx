import { describe, it, expect, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'
import api from '@/lib/api'
import { renderWithProviders } from '@/test/test-utils'
import MetricsPage from '../page'

vi.mock('@/lib/api', () => ({
  default: {
    get: vi.fn().mockResolvedValue({ data: { data: [], totals: { sent: 0, delivered: 0, bounced: 0, failed: 0, opened: 0, clicked: 0, complained: 0, delivery_rate: 0, open_rate: 0, bounce_rate: 0 } } }),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
    interceptors: {
      request: { use: vi.fn() },
      response: { use: vi.fn() },
    },
  },
}))

// Mock recharts to avoid SVG rendering issues in jsdom
vi.mock('recharts', async (importOriginal) => {
  const actual = await importOriginal<typeof import('recharts')>()
  return {
    ...actual,
    Area: ({ dataKey }: { dataKey: string }) => <div data-testid="trend">{dataKey}</div>,
    Tooltip: () => null,
    AreaChart: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
    Bar: () => null,
    BarChart: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
    CartesianGrid: () => null,
    XAxis: () => null,
    YAxis: () => null,
    ResponsiveContainer: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
  }
})

describe('MetricsPage', () => {
  it('switches to complaint counts locally once charts load', async () => {
    const counts = { sent: 12, delivered: 10, bounced: 1, failed: 1, opened: 6, clicked: 4, complained: 3 }
    vi.mocked(api.get).mockClear().mockResolvedValueOnce({
      data: { totals: { ...counts, delivery_rate: 83.3, open_rate: 50, bounce_rate: 8.3 },
        data: [{ date: 'Jan 1', ...counts }] },
    })
    renderWithProviders(<MetricsPage />)
    const select = await screen.findByRole('combobox', { name: 'Trend metric' }, { timeout: 5000 })
    expect(screen.getByTestId('trend')).toHaveTextContent('sent')
    fireEvent.change(select, { target: { value: 'complained' } })
    expect(screen.getByTestId('trend')).toHaveTextContent('complained')
    expect(screen.getByText('3')).toBeInTheDocument()
    expect(api.get).toHaveBeenCalledTimes(1)
  })

  it('isolates delivery problems without another request or changes to totals', async () => {
    const base = { sent: 5, delivered: 5, bounced: 0, failed: 0, opened: 3, clicked: 1, complained: 0 }
    vi.mocked(api.get).mockClear().mockResolvedValueOnce({
      data: {
        totals: { ...base, sent: 15, delivered: 12, bounced: 1, failed: 2, delivery_rate: 80, open_rate: 60, bounce_rate: 6.67 },
        data: [
          { ...base, date: 'Jan 1', bounced: 1, delivered: 4 },
          { ...base, date: 'Jan 2', failed: 2, delivered: 3 },
          { ...base, date: 'Jan 3' },
        ],
      },
    })
    renderWithProviders(<MetricsPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Table' }))
    const filters = within(await screen.findByRole('group', { name: 'Filter table' }))
    const choose = (name: string) => {
      const button = filters.getByRole('button', { name })
      fireEvent.click(button)
      expect(button).toHaveAttribute('aria-pressed', 'true')
    }
    choose('Failures')
    expect(screen.getByRole('rowheader')).toHaveTextContent('Jan 2')
    expect(screen.getAllByRole('columnheader')[1]).toHaveTextContent('Failed')
    expect(screen.getAllByRole('cell')[0]).toHaveTextContent('2')
    expect(screen.getByRole('status')).toHaveTextContent('1 of 3 rows')
    expect(screen.getByText('80.0%')).toBeInTheDocument()
    choose('Bounces')
    expect(screen.getByRole('rowheader')).toHaveTextContent('Jan 1')
    choose('Complaints')
    expect(screen.getByRole('status')).toHaveTextContent('No matching activity')
    expect(screen.queryByRole('table')).toBeNull()
    choose('All activity')
    expect(screen.getAllByRole('rowheader')).toHaveLength(3)
    expect(screen.getAllByRole('columnheader')[1]).toHaveTextContent('Sent')
    expect(api.get).toHaveBeenCalledTimes(1)
  })

  it('shows UTC dates across midnight and keeps older server labels usable', async () => {
    const base = { sent: 2, delivered: 2, bounced: 0, failed: 0, opened: 0, clicked: 0, complained: 1 }
    const totals = { ...base, delivery_rate: 100, open_rate: 0, bounce_rate: 0 }
    vi.mocked(api.get).mockClear()
      .mockResolvedValueOnce({ data: { totals, data: [] } })
      .mockResolvedValueOnce({ data: { totals, data: [
        { ...base, date: '23:00', period_start: '2026-12-31T23:00:00Z' },
        { ...base, date: '05:00', period_start: 'unknown' },
        { ...base, date: '10:00' },
        { ...base, date: '23:00', period_start: '2027-01-02T01:00:00+02:00' },
      ] } })
    renderWithProviders(<MetricsPage />)
    await screen.findByText('No metrics yet')
    fireEvent.click(screen.getByRole('button', { name: 'Table' }))
    fireEvent.click(screen.getByRole('button', { name: 'Last 24 Hours' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Complaints' }))
    expect(screen.getAllByRole('rowheader').map(el => el.querySelector('[data-value]')?.textContent)).toEqual([
      '12-31 23:00', '05:00', '10:00', '01-01 23:00',
    ])
    expect(api.get).toHaveBeenCalledTimes(2)
  })

  it('renders the page header', () => {
    renderWithProviders(<MetricsPage />)
    expect(screen.getByText('Metrics')).toBeInTheDocument()
  })

  it('renders the page description', () => {
    renderWithProviders(<MetricsPage />)
    expect(screen.getByText('Monitor your email performance')).toBeInTheDocument()
  })

  it('renders all four stat cards', () => {
    renderWithProviders(<MetricsPage />)
    expect(screen.getByText('Emails Sent')).toBeInTheDocument()
    expect(screen.getByText('Delivery Rate')).toBeInTheDocument()
    expect(screen.getByText('Open Rate')).toBeInTheDocument()
    expect(screen.getByText('Bounce Rate')).toBeInTheDocument()
  })
})
