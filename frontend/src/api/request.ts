import axios from 'axios'
import { message } from 'ant-design-vue'
import router from '@/router'

const request = axios.create({
  baseURL: '/api',
  timeout: 15000,
})

// 请求拦截：注入 JWT
request.interceptors.request.use((config) => {
  const token = localStorage.getItem('forum-token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 响应拦截：统一解包与错误处理
request.interceptors.response.use(
  (resp) => resp.data,
  (error) => {
    const status: number | undefined = error.response?.status
    const data: { error?: string } | undefined = error.response?.data

    if (status === 401) {
      localStorage.removeItem('forum-token')
      if (router.currentRoute.value.name !== 'login') {
        router.push({ name: 'login' })
      }
    }
    const msg = data?.error || error.message || '网络错误，请稍后重试'
    message.error(msg)
    return Promise.reject(error)
  },
)

export default request
