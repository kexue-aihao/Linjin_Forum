import { ref } from 'vue'
import { defineStore } from 'pinia'
import type { User } from '@/types'
import { fetchMe } from '@/api/auth'

const TOKEN_KEY = 'forum-token'

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem(TOKEN_KEY) || '')
  const user = ref<User | null>(null)

  function setToken(t: string) {
    token.value = t
    localStorage.setItem(TOKEN_KEY, t)
  }

  function setUser(u: User) {
    user.value = u
  }

  async function loadUser() {
    if (!token.value) return
    try {
      user.value = await fetchMe()
    } catch {
      // 401 已由拦截器处理
    }
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
  }

  return { token, user, setToken, setUser, loadUser, logout }
})
