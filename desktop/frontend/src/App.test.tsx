import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import App from './App'
import { cancelDownload, getJob, getProgress, listJobs, startDownload } from './services/jobHistory'

vi.mock('@wailsio/runtime', () => ({
  Events: { On: vi.fn(() => vi.fn()) },
}))

vi.mock('./services/jobHistory', () => ({
  cancelDownload: vi.fn(),
  getJob: vi.fn(),
  getProgress: vi.fn(),
  listJobs: vi.fn(),
  startDownload: vi.fn(),
}))

const summary = {
  id: '0123456789abcdef0123456789abcdef',
  name: 'Lecture 01',
  acquisitionStatus: 'succeeded',
  processingStatus: 'pending',
  createdAt: '2026-12-23T12:00:00Z',
  updatedAt: '2026-12-23T12:02:00Z',
}

const details = {
  id: summary.id,
  name: summary.name,
  acquisition: { status: 'succeeded', attempts: 1, updatedAt: summary.updatedAt },
  processing: { status: 'pending', attempts: 0, updatedAt: summary.createdAt },
  createdAt: summary.createdAt,
  updatedAt: summary.updatedAt,
}

describe('desktop download jobs', () => {
  afterEach(() => cleanup())

  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(getProgress).mockResolvedValue(null as never)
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

  it('shows a useful empty state and the add-download form', async () => {
    vi.mocked(listJobs).mockResolvedValue([] as never)
    render(<App />)
    expect(await screen.findByText('No jobs yet')).toBeInTheDocument()
    expect(screen.getByLabelText('Add a recording')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Start download' })).toBeDisabled()
  })

  it('starts a persisted download from a recording URL', async () => {
    const user = userEvent.setup()
    vi.mocked(listJobs).mockResolvedValueOnce([] as never).mockResolvedValue([summary] as never)
    vi.mocked(getJob).mockResolvedValue(details as never)
    vi.mocked(startDownload).mockResolvedValue(summary as never)

    render(<App />)

    const input = await screen.findByLabelText('Add a recording')
    await user.type(input, 'https://connect.example.com/recording-123/')
    await user.click(screen.getByRole('button', { name: 'Start download' }))

    expect(startDownload).toHaveBeenCalledWith('https://connect.example.com/recording-123/')
    expect(await screen.findByRole('heading', { name: 'Lecture 01' })).toBeInTheDocument()
  })

  it('offers cancellation only while acquisition is running', async () => {
    const user = userEvent.setup()
    const runningDetails = {
      ...details,
      acquisition: { ...details.acquisition, status: 'running' },
    }
    vi.mocked(listJobs).mockResolvedValue([{
      ...summary, acquisitionStatus: 'running',
    }] as never)
    vi.mocked(getJob).mockResolvedValue(runningDetails as never)
    vi.mocked(cancelDownload).mockResolvedValue(undefined as never)

    render(<App />)

    await user.click(await screen.findByRole('button', { name: 'Cancel download' }))
    expect(cancelDownload).toHaveBeenCalledWith(summary.id)
  })

  it('shows known transfer progress as a percentage', async () => {
    const runningDetails = {
      ...details,
      acquisition: { ...details.acquisition, status: 'running' },
    }
    vi.mocked(listJobs).mockResolvedValue([{
      ...summary, acquisitionStatus: 'running',
    }] as never)
    vi.mocked(getJob).mockResolvedValue(runningDetails as never)
    vi.mocked(getProgress).mockResolvedValue({
      jobId: summary.id,
      downloadedBytes: 512,
      totalBytes: 1024,
      totalKnown: true,
    } as never)

    render(<App />)
    expect(await screen.findByText('50% · 512 B / 1.0 KB')).toBeInTheDocument()
    expect(screen.getByRole('progressbar', { name: 'Video download progress' })).toHaveAttribute('aria-valuenow', '50')
  })

  it('shows indeterminate progress when the server does not report a total', async () => {
    const runningDetails = {
      ...details,
      acquisition: { ...details.acquisition, status: 'running' },
    }
    vi.mocked(listJobs).mockResolvedValue([{
      ...summary, acquisitionStatus: 'running',
    }] as never)
    vi.mocked(getJob).mockResolvedValue(runningDetails as never)
    vi.mocked(getProgress).mockResolvedValue({
      jobId: summary.id,
      downloadedBytes: 512,
      totalBytes: 0,
      totalKnown: false,
    } as never)

    render(<App />)
    expect(await screen.findByText('512 B')).toBeInTheDocument()
    expect(screen.getByRole('progressbar', { name: 'Video download progress' })).not.toHaveAttribute('aria-valuenow')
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
