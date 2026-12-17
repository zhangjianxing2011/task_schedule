import request from './request'

export interface TotpItem {
  id: number
  name: string
  issuer: string
  remark?: string
  algorithm: string
  digits: number
  period: number
  shareToken: string
  shareEnabled: boolean
  currentCode: string
  remaining: number
  createdAt: string
}

export interface CreateTotpParams {
  name: string
  issuer?: string
  remark?: string
  secret: string
  algorithm?: string
  digits?: number
  period?: number
  shareEnabled?: boolean
}

export interface UpdateTotpParams {
  name?: string
  issuer?: string
  remark?: string
  algorithm?: string
  digits?: number
  period?: number
  shareEnabled?: boolean
}

export interface ImportGoogleAuthParams {
  migrationUri: string
}

export interface PublicTotpResult {
  name: string
  issuer: string
  remark?: string
  code: string
  remaining: number
  period: number
}

export function getTotpListApi(signal?: AbortSignal) {
  return request.get<TotpItem[], TotpItem[]>('/totp', { signal })
}

export function createTotpApi(data: CreateTotpParams) {
  return request.post<TotpItem>('/totp', data)
}

export function updateTotpApi(id: number, data: UpdateTotpParams) {
  return request.put<TotpItem>(`/totp/${id}`, data)
}

export function importGoogleAuthApi(data: ImportGoogleAuthParams) {
  return request.post<TotpItem[]>('/totp/import', data)
}

export function toggleTotpShareApi(id: number, enabled: boolean) {
  return request.put<TotpItem>(`/totp/${id}/share`, { enabled })
}

export function regenerateTotpTokenApi(id: number) {
  return request.post<{ shareToken: string }>(`/totp/${id}/regenerate-token`)
}

export function deleteTotpApi(id: number) {
  return request.delete(`/totp/${id}`)
}

export function getPublicTotpApi(shareToken: string) {
  return request.get<PublicTotpResult>(`/public/totp/${shareToken}`)
}
