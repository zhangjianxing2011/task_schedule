import request from './request'

export interface DomainItem {
  id: number
  userId: number
  domain: string
  remark: string
  sslExpireAt: string | null
  domainExpireAt: string | null
  reminderDays: number
  enabled: boolean
  lastCheckedAt: string | null
  checkError: string
  createdAt: string
  updatedAt: string
}

export interface DomainListParams {
  page?: number
  pageSize?: number
  search?: string
  status?: string
  startTime?: string
  endTime?: string
}

export interface DomainListResult {
  total: number
  items: DomainItem[]
}

export interface CreateDomainParams {
  domain: string
  remark?: string
  reminderDays?: number
}

export interface UpdateDomainParams {
  domain?: string
  remark?: string
  reminderDays?: number
  enabled?: boolean
}

export function getDomainListApi(params: DomainListParams) {
  return request.get<DomainListResult>('/domains', { params })
}

export function createDomainApi(data: CreateDomainParams) {
  return request.post<DomainItem>('/domains', data)
}

export function updateDomainApi(id: number, data: UpdateDomainParams) {
  return request.put<DomainItem, DomainItem>(`/domains/${id}`, data)
}

export function deleteDomainApi(id: number) {
  return request.delete(`/domains/${id}`)
}

export function checkDomainApi(id: number) {
  return request.post<DomainItem, DomainItem>(`/domains/${id}/check`, undefined, { timeout: 180000 })
}
