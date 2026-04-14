import { defineStore } from 'pinia'
import type { User } from '~/types'
import { ApiError } from '~/utils/api-error'

function generateRandomString(length: number): string {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_'
  const array = new Uint8Array(length)
  crypto.getRandomValues(array)
  return Array.from(array, byte => chars[byte % chars.length]).join('')
}

async function generateCodeChallenge(verifier: string): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier))
  return btoa(String.fromCharCode(...new Uint8Array(digest)))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '')
}

export const useAuthStore = defineStore('auth', () => {
  const api = useApi()
  const router = useRouter()

  const user = ref<User | null>(null)
  const isLoading = ref(false)
  const isInitialized = ref(false)
  const initError = ref<string | null>(null)

  const isAuthenticated = computed(() => !!user.value)
  const isGuest = computed(() => user.value?.is_guest ?? false)

  async function init() {
    if (isInitialized.value) return
    isLoading.value = true
    initError.value = null
    try {
      const data = await api.get<User>('/auth/me')
      user.value = data
    } catch (e) {
      user.value = null
      if (e instanceof ApiError && e.status === 401) {
        // Not authenticated -- expected, not an error
      } else {
        initError.value = e instanceof Error ? e.message : 'Не удалось подключиться к серверу'
      }
    } finally {
      isLoading.value = false
      isInitialized.value = true
    }
  }

  async function loginVK() {
    const config = useRuntimeConfig()
    const redirectUri = `${window.location.origin}/login`

    const codeVerifier = generateRandomString(64)
    const state = generateRandomString(40)
    const codeChallenge = await generateCodeChallenge(codeVerifier)

    sessionStorage.setItem('vk_code_verifier', codeVerifier)
    sessionStorage.setItem('vk_state', state)

    const params = new URLSearchParams({
      response_type: 'code',
      client_id: config.public.vkClientId as string,
      redirect_uri: redirectUri,
      code_challenge: codeChallenge,
      code_challenge_method: 'S256',
      state,
    })

    window.location.href = `https://id.vk.ru/authorize?${params}`
  }

  async function handleVKCallback(params: {
    code: string
    codeVerifier: string
    deviceId: string
    state: string
    redirectUri: string
  }): Promise<User> {
    isLoading.value = true
    try {
      const data = await api.post<User>('/auth/vk', {
        code: params.code,
        code_verifier: params.codeVerifier,
        device_id: params.deviceId,
        state: params.state,
        redirect_uri: params.redirectUri,
      })
      user.value = data
      return data
    } finally {
      isLoading.value = false
    }
  }

  async function loginGuest(displayName: string): Promise<User> {
    isLoading.value = true
    try {
      const data = await api.post<User>('/auth/guest', { display_name: displayName })
      user.value = data
      return data
    } finally {
      isLoading.value = false
    }
  }

  async function logout() {
    try {
      await api.post('/auth/logout')
    } finally {
      user.value = null
      isInitialized.value = false
      router.push('/')
    }
  }

  return {
    user,
    isLoading,
    isAuthenticated,
    isGuest,
    isInitialized,
    initError,
    init,
    loginVK,
    handleVKCallback,
    loginGuest,
    logout,
  }
})
