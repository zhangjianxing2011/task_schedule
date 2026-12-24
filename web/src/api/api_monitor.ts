import request from './request'

export interface ApiMonitor {
  id: number
  userId: number
  name: string
  url: string
  method: string
  headers: string
  body: string
  timeoutSeconds: number
  expectedStatus: number
  assertType: 'contains' | 'not_contains' | 'json_path' | 'regex'
  assertTarget: string
  intervalMinutes: number
  cronSpec?: string
  useCron?: boolean
  enabled: boolean
  lastCheckAt?: string
  nextCheckAt?: string
  lastStatus: 'pending' | 'healthy' | 'failed'
  lastLatencyMs: number
  lastResponse: string
  lastError: string
  failCount: number
  createdAt: string
  updatedAt: string
}

export interface CreateApiMonitorParams {
  name: string
  url: string
  method?: string
  headers?: string
  body?: string
  timeoutSeconds?: number
  expectedStatus?: number
  assertType?: string
  assertTarget?: string
  intervalMinutes?: number
  cronSpec?: string
  useCron?: boolean
  enabled?: boolean
}

export interface UpdateApiMonitorParams {
  name?: string
  url?: string
  method?: string
  headers?: string
  body?: string
  timeoutSeconds?: number
  expectedStatus?: number
  assertType?: string
  assertTarget?: string
  intervalMinutes?: number
  cronSpec?: string
  useCron?: boolean
  enabled?: boolean
}

export interface CheckResult {
  success: boolean
  statusCode: number
  latencyMs: number
  responseText: string
  headers: Record<string, string>
  errorMsg: string
  checkTime: string
}

export interface ApiMonitorListParams {
  keyword?: string
  status?: string
  startTime?: string
  endTime?: string
  timeField?: string
}

export function getApiMonitorsApi(params?: ApiMonitorListParams) {
  return request.get<ApiMonitor[]>('/api-monitors', { params })
}

export function getApiMonitorApi(id: number) {
  return request.get<ApiMonitor>(`/api-monitors/${id}`)
}

export function createApiMonitorApi(data: CreateApiMonitorParams) {
  return request.post<ApiMonitor>('/api-monitors', data)
}

export function updateApiMonitorApi(id: number, data: UpdateApiMonitorParams) {
  return request.put<ApiMonitor>(`/api-monitors/${id}`, data)
}

export function deleteApiMonitorApi(id: number) {
  return request.delete(`/api-monitors/${id}`)
}

export function checkApiMonitorApi(id: number) {
  return request.post<CheckResult>(`/api-monitors/${id}/check`, undefined, { timeout: 180000 })
}

export function testDirectApi(data: CreateApiMonitorParams) {
  return request.post<CheckResult>('/api-monitors/test', data, { timeout: 180000 })
}
