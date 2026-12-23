import { useCallback, useEffect, useRef, useState } from 'react'
import { getJob, listJobs } from './services/jobHistory'

type JobSummary = NonNullable<Awaited<ReturnType<typeof listJobs>>>[number]
type JobDetails = Awaited<ReturnType<typeof getJob>>
type Stage = JobDetails['acquisition']

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? 'Unknown date'
    : new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(date)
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
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState('')
  const initialLoadStarted = useRef(false)

  const loadDetails = useCallback(async (id: string) => {
    try {
      const details = await getJob(id)
      setSelected(details)
      setSelectedID(id)
      setError('')
    } catch {
      setSelected(null)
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
        setError('')
        return
      }
      const nextSelectedID = nextJobs.some((job) => job.id === selectedID)
        ? selectedID
        : nextJobs[0].ID
      await loadDetails(nextSelectedID)
    } catch {
      setJobs([])
      setSelected(null)
      setSelectedID('')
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
  }, [refresh]) // Load persisted history once when the desktop window opens.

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

      <section className="workspace" aria-label="Job history">
        <aside className="job-panel">
          <div className="panel-heading">
            <div>
              <p className="eyebrow">LIBRARY</p>
              <h2>Job history</h2>
            </div>
            <span className="count">{jobs.length}</span>
          </div>
          {loading ? (
            <div className="state-card" role="status">Loading job history…</div>
          ) : error && jobs.length === 0 ? (
            <div className="state-card state-card--error" role="alert">{error}</div>
          ) : jobs.length === 0 ? (
            <div className="state-card">
              <span className="empty-icon" aria-hidden="true">▤</span>
              <strong>No jobs yet</strong>
              <span>Downloads started from the CLI will appear here.</span>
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
          {!selected && !loading ? (
            <div className="detail-empty">
              <span className="detail-empty-icon" aria-hidden="true">◫</span>
              <h2>Select a job</h2>
              <p>Choose an item from the history to inspect its acquisition and processing state.</p>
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
                <span className="updated-label">Updated {formatDate(selected.updatedAt)}</span>
              </div>

              <div className="stage-grid">
                <StageCard title="Acquisition" stage={selected.acquisition} />
                <StageCard title="Processing" stage={selected.processing} />
              </div>

              <div className="metadata-card">
                <div><span>Created</span><strong>{formatDate(selected.createdAt)}</strong></div>
                <div><span>Last updated</span><strong>{formatDate(selected.updatedAt)}</strong></div>
              </div>
              <p className="safety-note">Job history is read-only. A successful download does not mean media processing is complete.</p>
            </>
          ) : null}
        </section>
      </section>
      <footer className="app-footer"><span>ACDownloader</span><span>Local job history · Read only</span></footer>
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
