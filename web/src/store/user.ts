import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getProfileApi, type UserProfile } from '../api/auth'

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const cachedUser = localStorage.getItem('user')
  const profile = ref<UserProfile | null>(cachedUser ? JSON.parse(cachedUser) : null)

  function setToken(newToken: string) {
    token.value = newToken
    localStorage.setItem('token', newToken)
  }

  function setProfile(newProfile: UserProfile) {
    profile.value = newProfile
    localStorage.setItem('user', JSON.stringify(newProfile))
  }

  async function fetchProfile() {
    try {
      const res: any = await getProfileApi()
      if (res) {
        setProfile(res)
      }
    } catch (e) {
      // ignore
    }
  }

  function logout() {
    token.value = ''
    profile.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  return {
    token,
    profile,
    setToken,
    setProfile,
    fetchProfile,
    logout,
  }
})
