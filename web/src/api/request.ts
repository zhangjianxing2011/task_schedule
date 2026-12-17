import axios from 'axios'
import { ElMessage } from 'element-plus'

const instance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 15000,
})

// Request interceptor: add Bearer Token
instance.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// Response interceptor
instance.interceptors.response.use(
  (response) => {
    const res = response.data
    // If response format has code
    if (res && typeof res.code === 'number') {
      if (res.code === 0) {
        return res.data
      } else {
        ElMessage.error(res.message || '请求失败')
        return Promise.reject(new Error(res.message || 'Error'))
      }
    }
    return res
  },
  (error) => {
    if (axios.isCancel(error)) return Promise.reject(error)
    if (error.response) {
      const status = error.response.status
      const msg = error.response.data?.message

      if (status === 429) {
        ElMessage.error(msg || '请求过于频繁，请稍后再试')
      } else if (status === 401 && error.config?.url !== '/auth/login') {
        localStorage.removeItem('token')
        localStorage.removeItem('user')
        // Only redirect if not already on a public page
        if (!window.location.pathname.startsWith('/totp/view/') &&
            !window.location.pathname.startsWith('/login')) {
          ElMessage.warning('登录状态已失效，请重新登录')
          window.location.href = '/login'
        }
      } else {
        ElMessage.error(msg || '服务器响应异常')
      }
    } else {
      ElMessage.error(error.message || '网络连接异常')
    }
    return Promise.reject(error)
  }
)

export default instance
