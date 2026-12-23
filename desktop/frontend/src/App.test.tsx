import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import App from './App'
import { getJob, listJobs } from './services/jobHistory'

vi.mock('./services/jobHistory', () => ({
  getJob: vi.fn(),
  listJobs: vi.fn(),
}))

const summary = {
  ID: '0123456789abcdef0123456789abcdef',
  Name: 'Lecture 01',
  AcquisitionStatus: 'succeeded',
  ProcessingStatus: 'pending',
  CreatedAt: '2026-12-23T12:00:00Z',
  UpdatedAt: '2026-12-23T12:02:00Z',
}

const details = {
  ID: summary.ID,
  Name: summary.Name,
  Acquisition: { Status: 'succeeded', Attempts: 1, UpdatedAt: summary.UpdatedAt },
  Processing: { Status: 'pending', Attempts: 0, UpdatedAt: summary.CreatedAt },
  CreatedAt: summary.CreatedAt,
  UpdatedAt: summary.UpdatedAt,
}

describe('job history screen', () => {
  afterEach(() => cleanup())

  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('shows acquisition and processing as independent stages', async () => {
    vi.mocked(listJobs).mockResolvedValue([summary] as never)
    vi.mocked(getJob).mockResolvedValue(details as never)

    render(<App />)

    expect(await screen.findByRole('heading', { name: 'Lecture 01' })).toBeInTheDocument()
    expect(screen.getByText('Acquisition')).toBeInTheDocument()
    expect(screen.getByText('Processing')).toBeInTheDocument()
    expect(screen.getAllByText('Succeeded').length).toBeGreaterThan(0)
    expect(screen.getAllByText('Pending').length).toBeGreaterThan(0)
    expect(screen.getByText(/successful download does not mean media processing is complete/i)).toBeInTheDocument()
  })

  it('shows a useful empty state', async () => {
    vi.mocked(listJobs).mockResolvedValue([] as never)
    render(<App />)
    expect(await screen.findByText('No jobs yet')).toBeInTheDocument()
    expect(screen.getByText(/started from the CLI will appear here/i)).toBeInTheDocument()
  })

  it('shows a safe storage error state', async () => {
    vi.mocked(listJobs).mockRejectedValue(new Error('secret path /private/jobs?token=secret'))
    render(<App />)
    expect(await screen.findByRole('alert')).toHaveTextContent('Job history is unavailable')
    expect(screen.queryByText(/private|token=secret/i)).not.toBeInTheDocument()
  })

  it('refreshes history on explicit user action', async () => {
    const user = userEvent.setup()
    vi.mocked(listJobs).mockResolvedValue([summary] as never)
    vi.mocked(getJob).mockResolvedValue(details as never)
    render(<App />)
    await screen.findByRole('heading', { name: 'Lecture 01' })
    const callsBeforeRefresh = vi.mocked(listJobs).mock.calls.length
    await user.click(screen.getByRole('button', { name: /refresh/i }))
    expect(listJobs).toHaveBeenCalledTimes(callsBeforeRefresh + 1)
  })
})
