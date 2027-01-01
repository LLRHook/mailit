import { describe, it, expect, vi } from 'vitest'
import { fireEvent, screen } from '@testing-library/react'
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
