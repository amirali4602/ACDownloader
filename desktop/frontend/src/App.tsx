import { useCallback, useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { Events } from '@wailsio/runtime'
import { cancelDownload, getJob, getProgress, listJobs, startDownload } from './services/jobHistory'
import { cancelProcessing, inspectRecording, publishMP4, validateMP4 } from './services/processing'
import type { OutputExpectation } from './services/processing'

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
  const [inspection, setInspection] = useState<Awaited<ReturnType<typeof inspectRecording>> | null>(null)
  const [inspectionJobID, setInspectionJobID] = useState('')
  const [validation, setValidation] = useState<Awaited<ReturnType<typeof validateMP4>> | null>(null)
  const [processingBusy, setProcessingBusy] = useState(false)
  const [publishing, setPublishing] = useState(false)
  const [processingError, setProcessingError] = useState('')
  const [outputName, setOutputName] = useState('')
  const [overwrite, setOverwrite] = useState(false)
  const [videoCount, setVideoCount] = useState('')
  const [audioCount, setAudioCount] = useState('')
  const [subtitleCount, setSubtitleCount] = useState('')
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

  const currentInspection = inspectionJobID === selected?.id ? inspection : null
  const plan = currentInspection?.processing_plan
  const candidatePath = plan?.selected_input_paths?.length === 1 ? plan.selected_input_paths[0] : ''
  const validationSucceeded = Boolean(validation?.validation && validation.diagnostics.length === 0 && validation.candidate_path === candidatePath)

  const makeExpectation = (): OutputExpectation | null => {
    const streamCounts: Record<string, number> = {}
    for (const [kind, value] of [['video', videoCount], ['audio', audioCount], ['subtitle', subtitleCount]] as const) {
      if (!value.trim()) continue
      const count = Number(value)
      if (!Number.isInteger(count) || count < 0) return null
      streamCounts[kind] = count
    }
    if (Object.keys(streamCounts).length === 0 || Object.values(streamCounts).every((count) => count === 0)) return null
    return { container: 'mp4', streamCounts, minDuration: 0, maxDuration: 0 }
  }

  const inspectSelected = async () => {
    if (!selected) return
    setProcessingBusy(true)
    setProcessingError('')
    setValidation(null)
    try {
      const report = await inspectRecording(selected.id)
      setInspection(report)
      setInspectionJobID(selected.id)
      if (inspectionJobID !== selected.id) {
        setOutputName(selected.name.toLowerCase().endsWith('.mp4') ? selected.name : `${selected.name}.mp4`)
        setOverwrite(false)
        setVideoCount('')
        setAudioCount('')
        setSubtitleCount('')
      }
    } catch {
      setProcessingError('Unable to inspect this recording. Check that the download completed and FFprobe is installed.')
    } finally {
      setProcessingBusy(false)
    }
  }

  const validateSelected = async () => {
    if (!selected || !candidatePath) return
    const expectation = makeExpectation()
    if (!expectation) {
      setProcessingError('Enter explicit, valid stream counts. At least one expected stream is required.')
      return
    }
    setProcessingBusy(true)
    setProcessingError('')
    setValidation(null)
    try {
      const report = await validateMP4(selected.id, candidatePath, expectation)
      setValidation(report)
      if (!report.validation || report.diagnostics.length > 0) {
        setProcessingError(report.diagnostics.map((item) => item.message).join(' ') || 'The MP4 did not pass validation.')
      }
    } catch {
      setProcessingError('MP4 validation could not be completed. Check FFprobe and the recording assets.')
    } finally {
      setProcessingBusy(false)
    }
  }

  const publishSelected = async () => {
    if (!selected || !candidatePath || !validationSucceeded) return
    const expectation = makeExpectation()
    if (!expectation) {
      setProcessingError('Enter explicit, valid stream counts before publishing.')
      return
    }
    if (overwrite && !window.confirm('Replace the existing published MP4 if one already exists?')) return
    setProcessingBusy(true)
    setPublishing(true)
    setSelected((current) => current ? { ...current, processing: { ...current.processing, status: 'running' } } : current)
    setProcessingError('')
    try {
      const report = await publishMP4(selected.id, candidatePath, outputName, expectation, overwrite)
      if (report.diagnostics.length > 0) {
        setProcessingError(report.diagnostics.map((item) => item.message).join(' '))
      } else {
        setProcessingError(`Published ${report.output_name} · ${report.size_bytes} bytes · SHA-256 ${report.sha256}`)
      }
    } catch {
      setProcessingError('MP4 publication failed. Source files were preserved; review the destination and try again.')
    } finally {
      await refresh()
      await loadDetails(selected.id)
      setProcessingBusy(false)
      setPublishing(false)
    }
  }

  const cancelSelectedProcessing = async () => {
    if (!selected) return
    try {
      await cancelProcessing(selected.id)
    } catch {
      setProcessingError('No cancellable processing operation is currently running.')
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

              {selected.acquisition.status === 'succeeded' && (
                <section className="processing-workspace" aria-label="Media processing">
                  <div className="processing-heading">
                    <div>
                      <p className="eyebrow">PROCESSING WORKFLOW</p>
                      <h3>Inspect and publish media</h3>
                    </div>
                    <button className="start-button" type="button" onClick={() => void inspectSelected()} disabled={processingBusy}>
                      {processingBusy && !publishing ? 'Working…' : 'Inspect recording'}
                    </button>
                  </div>
                  <p className="processing-hint">Inspection is read-only. ACDownloader will only publish a canonical MP4 when the evidence plan selects one unambiguous candidate and explicit validation succeeds.</p>
                  {processingError && <p className={processingError.startsWith("Published ") ? "processing-success" : "processing-message"} role="status">{processingError}</p>}
                  {publishing && <div className="processing-running" role="status">Publishing validated MP4… <button className="cancel-button" type="button" onClick={() => void cancelSelectedProcessing()}>Cancel processing</button></div>}
                  {currentInspection && (
                    <>
                      <div className="processing-stats">
                        <span><strong>{currentInspection.manifest.assets.length}</strong> assets discovered</span>
                        <span><strong>{currentInspection.media_inspections.length}</strong> media files inspected</span>
                        <span><strong>{currentInspection.xml_evidence_count}</strong> XML evidence files parsed</span>
                      </div>
                      <div className="processing-subsection">
                        <h4>Recording assets</h4>
                        <ul className="asset-list">
                          {currentInspection.manifest.assets.map((asset) => (
                            <li key={asset.path}><span>{asset.path}</span><small>{asset.kind} · {formatBytes(asset.size_bytes)}</small></li>
                          ))}
                        </ul>
                      </div>
                      {currentInspection.media_inspections.length > 0 && (
                        <div className="processing-subsection">
                          <h4>Media inspection</h4>
                          <ul className="asset-list">
                            {currentInspection.media_inspections.map((media) => (
                              <li key={media.source_path}>
                                <span>{media.source_path}</span>
                                <small>{media.inspection.format.name || 'Unknown container'} · {media.inspection.streams?.length ?? 0} streams · {(media.inspection.streams ?? []).map((stream) => `${stream.codec_type || 'stream'}: ${stream.codec_name || 'unknown'}${stream.width_pixels && stream.height_pixels ? ` ${stream.width_pixels}×${stream.height_pixels}` : ''}${stream.channels ? ` ${stream.channels}ch` : ''}`).join(' · ')}</small>
                              </li>
                            ))}
                          </ul>
                        </div>
                      )}
                      <div className="processing-subsection">
                        <h4>Processing plan</h4>
                        {plan ? (
                          <>
                            <span className={statusClass(plan.status)}>{statusLabel(plan.status.replaceAll('_', ' '))}</span>
                            {plan.strategy && <p>Supported strategy: <strong>{plan.strategy}</strong></p>}
                            {(plan.candidates ?? []).map((candidate) => <p className="plan-candidate" key={candidate.source_path}>{candidate.source_path} · {candidate.kind}</p>)}
                            {(plan.reasons ?? []).map((reason, index) => <p className="plan-reason" key={`${reason.code}-${index}`}>{reason.detail}</p>)}
                          </>
                        ) : <p className="plan-reason">A processing plan is unavailable because required evidence could not be inspected.</p>}
                      </div>
                      {currentInspection.diagnostics.length > 0 && (
                        <div className="processing-subsection">
                          <h4>Inspection diagnostics</h4>
                          {currentInspection.diagnostics.map((item, index) => <p className="plan-reason" key={`${item.code}-${index}`}>{item.source_path ? `${item.source_path}: ` : ''}{item.message}</p>)}
                        </div>
                      )}
                      {plan?.status === 'validation_required' && candidatePath && (
                        <div className="processing-controls">
                          <h4>Validate the selected MP4</h4>
                          <p>Provide expected stream counts from the recording requirements. They are never inferred from filenames.</p>
                          <div className="expectation-grid">
                            <label>Video streams<input aria-label="Expected video streams" type="number" min="0" value={videoCount} onChange={(event) => { setVideoCount(event.target.value); setValidation(null) }} /></label>
                            <label>Audio streams<input aria-label="Expected audio streams" type="number" min="0" value={audioCount} onChange={(event) => { setAudioCount(event.target.value); setValidation(null) }} /></label>
                            <label>Subtitle streams<input aria-label="Expected subtitle streams" type="number" min="0" value={subtitleCount} onChange={(event) => { setSubtitleCount(event.target.value); setValidation(null) }} /></label>
                          </div>
                          <button className="refresh-button" type="button" onClick={() => void validateSelected()} disabled={processingBusy}>Validate selected MP4</button>
                          {validationSucceeded && <p className="processing-success" role="status">MP4 validation passed. The source remains unchanged.</p>}
                          {validation?.validation && <p className="processing-hint">Container: {validation.validation.format_name} · Duration: {validation.validation.duration_seconds.toFixed(2)} seconds</p>}
                          <div className="publish-controls">
                            <h4>Publish validated copy</h4>
                            <label>Output file name<input aria-label="Published MP4 file name" value={outputName} onChange={(event) => setOutputName(event.target.value)} placeholder="Lecture.mp4" /></label>
                            <label className="overwrite-option"><input type="checkbox" checked={overwrite} onChange={(event) => setOverwrite(event.target.checked)} /> Allow replacing an existing published MP4</label>
                            <button className="start-button" type="button" onClick={() => void publishSelected()} disabled={processingBusy || !validationSucceeded || !outputName.trim()}>
                              {publishing ? 'Publishing…' : 'Publish MP4'}
                            </button>
                            <p className="processing-hint">Published copies are saved under Downloads/ACDownloader/Published. Original recording assets are retained.</p>
                          </div>
                        </div>
                      )}
                    </>
                  )}
                </section>
              )}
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
