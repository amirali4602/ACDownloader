import { JobHistoryService } from '../../bindings/github.com/amirali4602/ACDownloader/desktop/history'

export const listJobs = () => JobHistoryService.ListJobs()
export const getJob = (id: string) => JobHistoryService.GetJob(id)
