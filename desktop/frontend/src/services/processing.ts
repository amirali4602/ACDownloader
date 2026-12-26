import { Service as DesktopProcessing } from '../../bindings/github.com/amirali4602/ACDownloader/desktop/processing'

export const inspectRecording = (jobID: string) => DesktopProcessing.InspectRecording(jobID)
export const validateMP4 = (jobID: string, candidatePath: string, expectation: OutputExpectation) =>
  DesktopProcessing.ValidateMP4(jobID, candidatePath, expectation)
export const publishMP4 = (jobID: string, candidatePath: string, outputName: string, expectation: OutputExpectation, overwrite: boolean) =>
  DesktopProcessing.PublishMP4(jobID, candidatePath, outputName, expectation, overwrite)
export const cancelProcessing = (jobID: string) => DesktopProcessing.CancelProcessing(jobID)

export type OutputExpectation = Parameters<typeof DesktopProcessing.ValidateMP4>[2]
