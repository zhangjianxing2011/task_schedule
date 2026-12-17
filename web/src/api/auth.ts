import request from './request'

export interface LoginParams {
  username: string
  password: string
}

export interface UserProfile {
  id: number
  username: string
  telegramBotToken: string
  telegramChatId: string
  telegramWebhookUrl?: string
  telegramWebhookSecret?: string
  defaultReminderDays: number
  domainCheckCron?: string
  reminderCheckCron?: string
  nextDomainCheck?: string
  nextReminderCheck?: string
  createdAt: string
}

export interface UpdateProfileParams {
  telegramBotToken?: string
  telegramChatId?: string
  telegramWebhookUrl?: string
  telegramWebhookSecret?: string
  defaultReminderDays?: number
  domainCheckCron?: string
  reminderCheckCron?: string
  newPassword?: string
}

export function loginApi(data: LoginParams) {
  return request.post<{ token: string; user: UserProfile }>('/auth/login', data)
}

export function getProfileApi() {
  return request.get<UserProfile>('/auth/profile')
}

export function updateProfileApi(data: UpdateProfileParams) {
  return request.put<UserProfile>('/auth/profile', data)
}

export function syncTelegramWebhookApi(data?: { webhookUrl?: string; secretToken?: string }) {
  return request.post<{ webhookUrl: string; secretToken: string; telegramInfo?: any }>('/telegram/sync-webhook', data || {})
}
