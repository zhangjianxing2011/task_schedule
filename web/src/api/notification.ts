import request from './request'

export interface NotificationLogItem {
  id: number
  userId: number
  type: string
  targetId: number
  targetName: string
  message: string
  success: boolean
  errorMsg: string
  sentAt: string
}

export interface NotificationLogListParams {
  page?: number
  pageSize?: number
  status?: string
  type?: string
  startTime?: string
  endTime?: string
  keyword?: string
}

export interface NotificationLogListResult {
  total: number
  items: NotificationLogItem[]
}

export interface DashboardStats {
  domainTotal: number
  domainExpiringSoon: number
  todoPending: number
  todoExpiringSoon: number
  totpCount: number
  apiMonitorTotal?: number
  apiMonitorFailed?: number
  notifyTodayCount: number
}

export function testTelegramApi() {
  return request.post('/notification/test')
}

export function getNotificationLogsApi(params: NotificationLogListParams) {
  return request.get<NotificationLogListResult>('/notification/logs', { params })
}

export function deleteNotificationLogApi(id: number) {
  return request.delete(`/notification/logs/${id}`)
}

export function getDashboardStatsApi() {
  return request.get<DashboardStats>('/dashboard/stats')
}
