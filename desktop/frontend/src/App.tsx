import { useCallback, useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { Events } from '@wailsio/runtime'
import { cancelDownload, getJob, getProgress, listJobs, startDownload } from './services/jobHistory'

type JobSummary = NonNullable<Awaited<ReturnType<typeof listJobs>>>[number]
type JobDetails = Awaited<ReturnType<typeof getJob>>
type Stage = JobDetails['acquisition']
type Progress = NonNullable<Awaited<ReturnType<typeof getProgress>>>

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? 'Unknown date'
    : new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

function formatBytes(value: number) {
  if (value < 1024) return `${value} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let amount = value / 1024
  let unit = 0
  while (amount >= 1024 && unit < units.length - 1) {
    amount /= 1024
    unit += 1
  }
  return `${amount.toFixed(1)} ${units[unit]}`
}

function statusLabel(status: string) {
  return status.charAt(0).toUpperCase() + status.slice(1)
}

function statusClass(status: string) {
  return `status status--${status.toLowerCase()}`
}

export default function App() {
  const [jobs, setJobs] = useState<JobSummary[]>([])
  const [selected, setSelected] = useState<JobDetails | null>(null)
  const [selectedID, setSelectedID] = useState('')
  const [progress, setProgress] = useState<Progress | null>(null)
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState('')
  const [recordingURL, setRecordingURL] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [submitError, setSubmitError] = useState('')
  const [actionError, setActionError] = useState('')
  const initialLoadStarted = useRef(false)

  const loadDetails = useCallback(async (id: string) => {
    try {
      const [details, currentProgress] = await Promise.all([getJob(id), getProgress(id)])
      setSelected(details)
      setSelectedID(id)
      setProgress(currentProgress ?? null)
      setError('')
    } catch {
      setSelected(null)
      setProgress(null)
      setError('Unable to load this job. Refresh the history and try again.')
    }
  }, [])

  const refresh = useCallback(async () => {
    const isInitial = jobs.length === 0 && !selectedID
    setLoading(isInitial)
    setRefreshing(!isInitial)
    setError('')
    try {
      const nextJobs = (await listJobs()) ?? []
      setJobs(nextJobs)
      if (nextJobs.length === 0) {
        setSelected(null)
        setSelectedID('')
        setProgress(null)
        setError('')
        return
      }
      const nextSelectedID = nextJobs.some((job) => job.id === selectedID)
        ? selectedID
        : nextJobs[0].id
      await loadDetails(nextSelectedID)
    } catch {
      setJobs([])
      setSelected(null)
      setSelectedID('')
      setProgress(null)
      setError('Job history is unavailable. Check the local jobs store and try again.')
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }, [jobs.length, loadDetails, selectedID])

  useEffect(() => {
    if (initialLoadStarted.current) return
    initialLoadStarted.current = true
    void refresh()
  }, [refresh])

  useEffect(() => {
    const stopJobUpdates = Events.On('desktop:job-updated', () => void refresh())
    const stopProgressUpdates = Events.On('desktop:download-progress', () => {
      if (!selectedID) return
      void getProgress(selectedID).then((value) => setProgress(value ?? null)).catch(() => undefined)
    })
    return () => {
      stopJobUpdates()
      stopProgressUpdates()
    }
  }, [refresh, selectedID])

  useEffect(() => {
    if (!jobs.some((job) => job.acquisitionStatus === 'pending' || job.acquisitionStatus === 'running')) return
    const timer = window.setInterval(() => void refresh(), 1500)
    return () => window.clearInterval(timer)
  }, [jobs, refresh])

  const submitDownload = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const value = recordingURL.trim()
    if (!value) return
    setSubmitting(true)
    setSubmitError('')
    setActionError('')
    try {
      const created = await startDownload(value)
      setRecordingURL('')
      setSelectedID(created.id)
      await refresh()
      await loadDetails(created.id)
    } catch {
      setSubmitError('Unable to start this download. Check the recording URL and try again.')
    } finally {
      setSubmitting(false)
    }
  }

  const cancelSelected = async () => {
    if (!selected) return
    setActionError('')
    try {
      await cancelDownload(selected.id)
      await refresh()
      await loadDetails(selected.id)
    } catch {
      setActionError('This download could not be cancelled. Refresh the job status and try again.')
    }
  }

  const isSelectedRunning = selected?.acquisition.status === 'running'
  const progressPercent = progress?.totalKnown && progress.totalBytes > 0
    ? Math.min(100, Math.floor((progress.downloadedBytes / progress.totalBytes) * 100))
    : null

  return (
    <main className="app-shell">
      <header className="topbar">
        <div className="brand">
          <div className="brand-mark" aria-hidden="true">AC</div>
          <div>
            <p className="eyebrow">ADOBE CONNECT</p>
            <h1>ACDownloader</h1>
          </div>
        </div>
        <button className="refresh-button" type="button" onClick={() => void refresh()} disabled={loading || refreshing}>
          <span aria-hidden="true">↻</span>
          {refreshing ? 'Refreshing…' : 'Refresh'}
        </button>
      </header>

      <section className="workspace" aria-label="Download jobs">
        <aside className="job-panel">
          <div className="panel-heading">
            <div>
              <p className="eyebrow">LIBRARY</p>
              <h2>Job history</h2>
            </div>
            <span className="count">{jobs.length}</span>
          </div>

          <form className="add-download-form" onSubmit={(event) => void submitDownload(event)}>
            <label htmlFor="recording-url">Add a recording</label>
            <input
              id="recording-url"
              type="url"
              required
              value={recordingURL}
              onChange={(event) => setRecordingURL(event.target.value)}
              placeholder="https://example.adobeconnect.com/recording/"
              autoComplete="url"
            />
            <button className="start-button" type="submit" disabled={submitting || !recordingURL.trim()}>
              {submitting ? 'Adding…' : 'Start download'}
            </button>
            {submitError && <p className="form-error" role="alert">{submitError}</p>}
            <p className="form-hint">Use a recording URL you are authorized to access. A session-bearing URL is used only for the active request and is not shown in job history.</p>
          </form>

          {loading ? (
            <div className="state-card" role="status">Loading job history…</div>
          ) : error && jobs.length === 0 ? (
            <div className="state-card state-card--error" role="alert">{error}</div>
          ) : jobs.length === 0 ? (
            <div className="state-card">
              <span className="empty-icon" aria-hidden="true">▤</span>
              <strong>No jobs yet</strong>
              <span>Add a recording above or download one from the CLI.</span>
            </div>
          ) : (
            <div className="job-list">
              {jobs.map((job) => (
                <button
                  className={`job-row ${selectedID === job.id ? 'job-row--selected' : ''}`}
                  key={job.id}
                  type="button"
                  onClick={() => void loadDetails(job.id)}
                  aria-pressed={selectedID === job.id}
                >
                  <span className="job-row-title">{job.name}</span>
                  <span className="job-row-date">{formatDate(job.createdAt)}</span>
                  <span className="job-row-statuses">
                    <span className={statusClass(job.acquisitionStatus)}>Acquisition {statusLabel(job.acquisitionStatus)}</span>
                    <span className={statusClass(job.processingStatus)}>Processing {statusLabel(job.processingStatus)}</span>
                  </span>
                </button>
              ))}
            </div>
          )}
        </aside>

        <section className="detail-panel" aria-label="Selected job details">
          {error && jobs.length > 0 && <div className="inline-error" role="alert">{error}</div>}
          {actionError && <div className="inline-error" role="alert">{actionError}</div>}
          {!selected && !loading ? (
            <div className="detail-empty">
              <span className="detail-empty-icon" aria-hidden="true">◫</span>
              <h2>Select a job</h2>
              <p>Choose a job to inspect its acquisition and processing state.</p>
            </div>
          ) : loading ? (
            <div className="detail-empty" role="status">Loading…</div>
          ) : selected ? (
            <>
              <div className="detail-heading">
                <div>
                  <p className="eyebrow">JOB DETAILS</p>
                  <h2>{selected.name}</h2>
                  <p className="job-id">ID · {selected.id}</p>
                </div>
                <div className="detail-actions">
                  <span className="updated-label">Updated {formatDate(selected.updatedAt)}</span>
                  {isSelectedRunning && <button className="cancel-button" type="button" onClick={() => void cancelSelected()}>Cancel download</button>}
                </div>
              </div>

              <div className="stage-grid">
                <StageCard title="Acquisition" stage={selected.acquisition} />
                <StageCard title="Processing" stage={selected.processing} />
              </div>

              {isSelectedRunning && (
                <section className="progress-card" aria-label="Download progress">
                  <div className="progress-heading">
                    <strong>Download progress</strong>
                    {progressPercent === null
                      ? <span>{progress ? formatBytes(progress.downloadedBytes) : 'Preparing download…'}</span>
                      : <span>{progressPercent}% · {formatBytes(progress?.downloadedBytes ?? 0)} / {formatBytes(progress?.totalBytes ?? 0)}</span>}
                  </div>
                  <div className="progress-track" role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={progressPercent ?? undefined} aria-label="Video download progress">
                    {progressPercent !== null && <div className="progress-fill" style={{ width: `${progressPercent}%` }} />}
                  </div>
                  <p>Progress is reported for the video transfer when the server provides byte counts. Other acquisition steps may not have a measurable percentage.</p>
                </section>
              )}

              <div className="metadata-card">
                <div><span>Created</span><strong>{formatDate(selected.createdAt)}</strong></div>
                <div><span>Last updated</span><strong>{formatDate(selected.updatedAt)}</strong></div>
              </div>
              <p className="safety-note">Acquisition and processing are separate. A successful download does not mean media processing is complete.</p>
            </>
          ) : null}
        </section>
      </section>
      <footer className="app-footer"><span>ACDownloader</span><span>Local job history · Desktop acquisition</span></footer>
    </main>
  )
}

function StageCard({ title, stage }: { title: string; stage: Stage }) {
  return (
    <article className="stage-card">
      <div className="stage-card-heading">
        <h3>{title}</h3>
        <span className={statusClass(stage.status)}>{statusLabel(stage.status)}</span>
      </div>
      <div className="stage-metric">
        <span>Attempts</span>
        <strong>{stage.attempts}</strong>
      </div>
      <div className="stage-metric">
        <span>Stage updated</span>
        <strong>{formatDate(stage.updatedAt)}</strong>
      </div>
    </article>
  )
}
