<template>
  <div class="mx-auto max-w-lg w-full px-4 py-8 sm:py-12">
    <div class="flex items-center justify-between mb-8">
      <div class="flex items-center gap-2">
        <span
          class="size-2 rounded-full"
          :class="gameStore.isConnected ? 'bg-green-500' : 'bg-amber-500 animate-pulse-dot'"
        />
        <span class="text-xs text-muted">
          {{ gameStore.isConnected ? 'Подключено' : 'Подключение…' }}
        </span>
      </div>
      <UBadge v-if="gameStore.isOrganizer" color="primary" variant="soft" size="xs" icon="i-lucide-crown">
        Организатор
      </UBadge>
    </div>

    <div class="text-center mb-10 animate-fade-in-up">
      <p class="text-xs font-semibold text-muted uppercase tracking-widest mb-3">Код комнаты</p>
      <div class="flex justify-center gap-1.5 sm:gap-2">
        <span
          v-for="char in roomCodeChars"
          :key="char.index"
          class="room-code-char bg-elevated border border-default text-highlighted"
        >
          {{ char.value }}
        </span>
      </div>
      <p class="mt-3 text-xs text-muted">Поделитесь кодом с участниками</p>
    </div>

    <div class="rounded-2xl border border-default bg-elevated overflow-hidden mb-6 animate-fade-in-up" style="animation-delay: 100ms">
      <div class="flex items-center justify-between px-4 sm:px-5 py-3 border-b border-default">
        <span class="text-sm font-semibold text-highlighted">Участники</span>
        <UBadge color="neutral" variant="soft" class="font-bold">{{ gameStore.players.length }}</UBadge>
      </div>

      <div v-if="gameStore.players.length === 0" class="py-12 text-center text-muted">
        <UIcon name="i-lucide-users" class="size-8 mx-auto mb-2 opacity-30" />
        <p class="text-sm">Ожидание участников…</p>
      </div>

      <TransitionGroup v-else tag="ul" name="player-list" class="divide-y divide-default">
        <li
          v-for="player in gameStore.players"
          :key="player.user_id"
          class="flex items-center gap-3 px-4 sm:px-5 py-3"
        >
          <img
            :src="avatarUrl(player.avatar_url, player.user_id)"
            :alt="player.display_name"
            class="size-8 rounded-full object-cover shrink-0"
          />
          <div class="flex-1 min-w-0 flex items-center gap-2">
            <span class="text-sm font-medium text-highlighted truncate">
              {{ player.display_name }}
            </span>
            <UBadge
              v-if="player.user_id === currentUserId"
              size="xs"
              color="primary"
              variant="soft"
            >
              Вы
            </UBadge>
          </div>
          <UButton
            v-if="gameStore.isOrganizer"
            size="xs"
            color="error"
            variant="ghost"
            icon="i-lucide-x"
            :square="true"
            @click="gameStore.kickPlayer(player.user_id)"
          />
        </li>
      </TransitionGroup>
    </div>

    <div v-if="gameStore.isOrganizer" class="animate-fade-in-up" style="animation-delay: 200ms">
      <UButton
        size="xl"
        block
        icon="i-lucide-play"
        :disabled="gameStore.players.length < 1"
        :loading="isStarting"
        @click="handleStart"
      >
        Начать квиз
      </UButton>
      <p v-if="gameStore.players.length < 1" class="text-xs text-center text-muted mt-2">
        Нужен хотя бы один участник
      </p>
    </div>

    <div v-else class="flex flex-col items-center py-6 gap-3 animate-fade-in-up" style="animation-delay: 200ms">
      <div class="flex gap-2">
        <span
          v-for="i in 3"
          :key="i"
          class="size-2 rounded-full bg-primary animate-pulse-dot"
          :style="{ animationDelay: `${(i - 1) * 0.25}s` }"
        />
      </div>
      <p class="text-muted text-sm">Ожидание начала…</p>
    </div>

    <UModal v-model:open="wasKicked" :dismissible="false" title="Вы удалены из комнаты">
      <template #body>
        <p class="text-sm text-muted">Организатор удалил вас из этой комнаты.</p>
      </template>
      <template #footer>
        <UButton block @click="router.replace('/')">На главную</UButton>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { QuizSession } from '~/types'
import { avatarUrl } from '~/utils/avatar'

definePageMeta({ layout: 'default' })

const route = useRoute()
const router = useRouter()
const api = useApi()
const authStore = useAuthStore()
const gameStore = useGameStore()

const sessionId = route.params.sessionId as string
const roomCode = ref('')
const isStarting = ref(false)
const wasKicked = ref(false)

const roomCodeChars = computed(() =>
  roomCode.value.split('').map((value, index) => ({ value, index })),
)

onMounted(async () => {
  let isOrganizer = false
  try {
    const session = await api.get<QuizSession>(`/sessions/${sessionId}`)
    roomCode.value = session.room_code
    isOrganizer = session.organizer_id === authStore.user?.id
  } catch {
    roomCode.value = '------'
  }

  if (!gameStore.isConnected || gameStore.sessionId !== sessionId) {
    gameStore.connect(sessionId, isOrganizer)
  }
})

watch(() => gameStore.phase, (phase) => {
  if (phase === 'question') {
    router.replace(`/play/${sessionId}`)
  }
})

const currentUserId = computed(() => authStore.user?.id)

watch(() => gameStore.players, (newPlayers, oldPlayers) => {
  if (!currentUserId.value) return
  const wasInRoom = oldPlayers.some(p => p.user_id === currentUserId.value)
  const stillInRoom = newPlayers.some(p => p.user_id === currentUserId.value)
  if (wasInRoom && !stillInRoom && gameStore.phase === 'lobby') {
    wasKicked.value = true
  }
}, { deep: true })

async function handleStart() {
  isStarting.value = true
  try {
    gameStore.startQuiz()
  } finally {
    isStarting.value = false
  }
}
</script>

<style scoped>
.player-list-enter-active {
  transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);
}
.player-list-enter-from {
  opacity: 0;
  transform: translateX(-8px);
}
.player-list-leave-active {
  transition: all 0.2s ease-in;
}
.player-list-leave-to {
  opacity: 0;
  transform: translateX(12px);
}
</style>
