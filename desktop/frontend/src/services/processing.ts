import { Service as DesktopProcessing } from '../../bindings/github.com/amirali4602/ACDownloader/desktop/processing'
import type { OutputExpectation as GeneratedOutputExpectation } from '../../bindings/github.com/amirali4602/ACDownloader/internal/media/models'

export interface OutputExpectation {
  container: string
  streamCounts: Record<string, number>
  minDuration: number
  maxDuration: number
}

export interface InspectionReport {
  manifest: { assets: Array<{ path: string; kind: string; size_bytes: number }> }
  xml_evidence_count: number
  media_inspections: Array<{
    source_path: string
    inspection: {
      format: { name?: string }
      streams: Array<{
        codec_type?: string
        codec_name?: string
        width_pixels?: number
        height_pixels?: number
        channels?: number
      }>
    }
  }>
  processing_plan?: {
    status: string
    strategy?: string
    candidates: Array<{ source_path: string; kind: string; size_bytes: number }>
    selected_input_paths: string[]
    reasons: Array<{ code: string; detail: string }>
  }
  diagnostics: Array<{ code: string; source_path?: string; message: string }>
}

export interface ValidationReport {
  candidate_path: string
  validation?: { format_name: string; duration_seconds: number; stream_counts: Record<string, number> }
  diagnostics: Array<{ code: string; message: string }>
}

export interface PublishReport {
  output_name: string
  size_bytes: number
  sha256: string
  diagnostics: Array<{ code: string; message: string }>
}

const toGeneratedExpectation = (expectation: OutputExpectation): GeneratedOutputExpectation => ({
  Container: expectation.container,
  StreamCounts: expectation.streamCounts,
  MinDuration: expectation.minDuration,
  MaxDuration: expectation.maxDuration,
})

export const inspectRecording = (jobID: string): Promise<InspectionReport> =>
  DesktopProcessing.InspectRecording(jobID) as Promise<InspectionReport>
export const validateMP4 = (jobID: string, candidatePath: string, expectation: OutputExpectation): Promise<ValidationReport> =>
  DesktopProcessing.ValidateMP4(jobID, candidatePath, toGeneratedExpectation(expectation)) as Promise<ValidationReport>
export const publishMP4 = (jobID: string, candidatePath: string, outputName: string, expectation: OutputExpectation, overwrite: boolean): Promise<PublishReport> =>
  DesktopProcessing.PublishMP4(jobID, candidatePath, outputName, toGeneratedExpectation(expectation), overwrite) as Promise<PublishReport>
export const cancelProcessing = (jobID: string) => DesktopProcessing.CancelProcessing(jobID)
