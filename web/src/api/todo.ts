import request from './request'

export interface TodoItem {
  id: number
  userId: number
  title: string
  description: string
  category: string
  expireAt: string
  reminderDays: number
  remindAt?: string | null
  status: 'pending' | 'done' | 'expired'
  remindedAt: string | null
  createdAt: string
  updatedAt: string
}

export interface TodoListParams {
  page?: number
  pageSize?: number
  status?: string
  category?: string
  search?: string
}

export interface TodoListResult {
  total: number
  items: TodoItem[]
}

export interface CategoryItem {
  id: number
  name: string
  isDefault: boolean
  count: number
}

export interface CreateTodoParams {
  title: string
  description?: string
  category?: string
  expireAt: string
  reminderDays?: number
  remindAt?: string | null
}

export interface UpdateTodoParams {
  title?: string
  description?: string
  category?: string
  expireAt?: string
  reminderDays?: number
  remindAt?: string | null
  status?: string
}

export function getTodoListApi(params: TodoListParams) {
  return request.get<TodoListResult>('/todos', { params })
}

export function createTodoApi(data: CreateTodoParams) {
  return request.post<TodoItem>('/todos', data)
}

export function updateTodoApi(id: number, data: UpdateTodoParams) {
  return request.put<TodoItem>(`/todos/${id}`, data)
}

export function markTodoDoneApi(id: number) {
  return request.put<TodoItem>(`/todos/${id}/done`)
}

export function deleteTodoApi(id: number) {
  return request.delete(`/todos/${id}`)
}

export function getTodoCategoriesApi() {
  return request.get<CategoryItem[]>('/todos/categories')
}

export function createTodoCategoryApi(name: string) {
  return request.post<CategoryItem>('/todos/categories', { name })
}

export function deleteTodoCategoryApi(id: number) {
  return request.delete(`/todos/categories/${id}`)
}
