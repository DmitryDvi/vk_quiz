<template>
  <div class="flex-1 flex items-center justify-center px-4">
    <div class="w-full max-w-sm animate-fade-in-up">
      <div class="rounded-2xl border border-default bg-elevated/60 backdrop-blur-sm p-6 sm:p-8 text-center">
        <h1 class="text-2xl font-bold text-highlighted mb-2">Вход</h1>

        <template v-if="isProcessingCallback">
          <div class="flex flex-col items-center gap-4 mt-8 mb-4">
            <UIcon name="i-lucide-loader-2" class="size-8 text-primary animate-spin" />
            <p class="text-muted text-sm">Выполняется вход…</p>
          </div>
        </template>

        <template v-else-if="callbackError">
          <p class="text-sm text-muted mb-6">Не удалось войти через VK ID.</p>
          <div class="rounded-xl bg-red-500/10 border border-red-500/20 p-4 mb-6 text-sm text-red-600 dark:text-red-400 text-left">
            {{ callbackError }}
          </div>
          <UButton size="lg" block @click="loginWithVK">
            Попробовать снова
          </UButton>
        </template>

        <template v-else>
          <p class="text-sm text-muted text-balance mb-4">Войдите, чтобы создавать свои квизы и отслеживать результаты</p>
          <UButton size="lg" block icon="i-lucide-log-in" @click="loginWithVK">
            Войти через VK ID
          </UButton>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { getErrorMessage } from '~/utils/api-error'

definePageMeta({ layout: 'default', middleware: 'guest' })

const authStore = useAuthStore()
const route = useRoute()
const router = useRouter()

const isProcessingCallback = ref(false)
const callbackError = ref('')

async function loginWithVK() {
  await authStore.loginVK()
}

onMounted(async () => {
  const code = route.query.code as string | undefined
  if (!code) return

  const state = route.query.state as string | undefined
  const deviceId = route.query.device_id as string | undefined

  const savedState = sessionStorage.getItem('vk_state')
  const codeVerifier = sessionStorage.getItem('vk_code_verifier')
  sessionStorage.removeItem('vk_state')
  sessionStorage.removeItem('vk_code_verifier')

  if (!state || state !== savedState) {
    callbackError.value = 'Ошибка безопасности: несовпадение параметра state'
    return
  }
  if (!codeVerifier) {
    callbackError.value = 'Ошибка: отсутствует code_verifier'
    return
  }

  isProcessingCallback.value = true
  callbackError.value = ''

  try {
    const redirectUri = `${window.location.origin}/login`
    await authStore.handleVKCallback({
      code,
      codeVerifier,
      deviceId: deviceId || '',
      state,
      redirectUri,
    })
    const redirectTo = (route.query.redirect as string) || '/dashboard'
    router.replace(redirectTo)
  } catch (e) {
    isProcessingCallback.value = false
    callbackError.value = getErrorMessage(e)
  }
})
</script>
