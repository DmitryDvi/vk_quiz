<template>
  <div class="relative flex flex-col items-center justify-center flex-1 px-4 overflow-hidden">
    <div class="relative z-10 w-full max-w-md flex flex-col items-center">
      <div class="text-center mb-10 sm:mb-12 animate-fade-in-up">
        <h1 class="text-4xl sm:text-5xl font-extrabold tracking-tight text-highlighted mb-3">
          VK Quiz
        </h1>
        <p class="text-base sm:text-lg text-muted max-w-sm mx-auto leading-relaxed">
          Квизы в реальном времени. Создавайте, играйте, соревнуйтесь.
        </p>
      </div>

      <div
        class="w-full rounded-2xl border border-default bg-elevated/60 backdrop-blur-sm p-5 sm:p-6 animate-fade-in-up"
        style="animation-delay: 100ms"
      >
        <p class="text-sm font-medium text-muted mb-4 text-center">Введите код комнаты</p>
        <form class="flex gap-2.5" @submit.prevent="joinByCode">
          <UInput
            :model-value="roomCode"
            placeholder="ABCDEF"
            size="xl"
            class="flex-1 font-mono tracking-widest uppercase text-center"
            :maxlength="6"
            :disabled="isJoining"
            autocomplete="off"
            spellcheck="false"
            @update:model-value="(v: string) => { roomCode = v.replace(/[^a-zA-Z0-9]/g, '').toUpperCase().slice(0, 6); errorMessage = '' }"
          />
          <UButton
            type="submit"
            size="xl"
            :disabled="roomCode.length < 6"
            :loading="isJoining"
            icon="i-lucide-arrow-right"
          >
            <span class="hidden sm:inline">Войти</span>
          </UButton>
        </form>
        <p v-if="errorMessage" class="mt-3 text-sm text-center text-red-500 animate-fade-in">
          {{ errorMessage }}
        </p>
      </div>

      <div
        class="flex flex-col sm:flex-row items-center gap-3 mt-6 animate-fade-in-up"
        style="animation-delay: 200ms"
      >
        <template v-if="authStore.isAuthenticated && !authStore.isGuest">
          <NuxtLink to="/dashboard">
            <UButton variant="ghost" color="neutral" size="sm" icon="i-lucide-layout-dashboard">
              Панель управления
            </UButton>
          </NuxtLink>
          <NuxtLink to="/dashboard/quizzes/new">
            <UButton variant="ghost" color="neutral" size="sm" icon="i-lucide-plus">
              Создать квиз
            </UButton>
          </NuxtLink>
        </template>
        <template v-else>
          <NuxtLink to="/login">
            <UButton variant="ghost" color="neutral" size="sm" icon="i-lucide-log-in">
              Войти и создать свой квиз
            </UButton>
          </NuxtLink>
        </template>
      </div>
    </div>

    <UModal
      v-model:open="showGuestModal"
      title="Войти как гость"
      :dismissible="!isJoining"
    >
      <template #body>
        <p class="text-sm text-muted mb-4">
          Введите имя, которое будут видеть другие участники.
        </p>
        <UInput
          v-model="guestName"
          placeholder="Ваше имя"
          size="lg"
          :maxlength="32"
          :disabled="isJoining"
          autofocus
          @keyup.enter="joinAsGuest"
        />
      </template>
      <template #footer>
        <UButton
          color="neutral"
          variant="outline"
          :disabled="isJoining"
          @click="showGuestModal = false"
        >
          Отмена
        </UButton>
        <UButton
          :loading="isJoining"
          :disabled="guestName.trim().length < 2"
          icon="i-lucide-users"
          @click="joinAsGuest"
        >
          Войти
        </UButton>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { SessionLookup, SessionParticipant } from '~/types'
import { getErrorMessage } from '~/utils/api-error'

const api = useApi()
const authStore = useAuthStore()
const router = useRouter()
const toast = useToast()

const roomCode = ref('')
const isJoining = ref(false)
const errorMessage = ref('')

const showGuestModal = ref(false)
const guestName = ref('')
const pendingSessionId = ref('')

async function joinByCode() {
  if (roomCode.value.length < 6 || isJoining.value) return
  errorMessage.value = ''
  isJoining.value = true

  try {
    const session = await api.get<SessionLookup>('/sessions/lookup', { room_code: roomCode.value })

    if (session.status === 'finished') {
      errorMessage.value = 'Сессия уже завершена'
      return
    }

    if (authStore.isAuthenticated) {
      if (authStore.isGuest && !session.allow_guests) {
        errorMessage.value = 'Этот квиз не разрешает участие гостей'
      } else {
        try {
          await joinSession(session.id)
        } catch (e) {
          errorMessage.value = getErrorMessage(e)
        }
      }
    } else if (session.allow_guests) {
      pendingSessionId.value = session.id
      guestName.value = ''
      showGuestModal.value = true
    } else {
      router.push({ path: '/login', query: { redirect: `/lobby/${session.id}` } })
    }
  } catch {
    errorMessage.value = 'Комната не найдена'
  } finally {
    isJoining.value = false
  }
}

async function joinSession(sessionId: string) {
  const participant = await api.post<SessionParticipant>('/sessions/join', { session_id: sessionId })
  router.push(`/lobby/${participant.quiz_session_id}`)
}

async function joinAsGuest() {
  if (guestName.value.trim().length < 2 || isJoining.value) return
  isJoining.value = true

  try {
    await authStore.loginGuest(guestName.value.trim())
    await joinSession(pendingSessionId.value)
    showGuestModal.value = false
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  } finally {
    isJoining.value = false
  }
}
</script>
