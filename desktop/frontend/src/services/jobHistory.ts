import { JobHistoryService } from '../../bindings/github.com/amirali4602/ACDownloader/desktop/history'
import { Service as AcquisitionService } from '../../bindings/github.com/amirali4602/ACDownloader/desktop/acquisition'

export const listJobs = () => JobHistoryService.ListJobs()
export const getJob = (id: string) => JobHistoryService.GetJob(id)
export const startDownload = (url: string) => AcquisitionService.StartDownload(url)
export const cancelDownload = (id: string) => AcquisitionService.CancelDownload(id)
export const getProgress = (id: string) => AcquisitionService.GetProgress(id)
