<template>
  <div class="mx-auto max-w-xl w-full px-4 py-8 sm:py-12">
    <div v-if="loading" class="space-y-4">
      <USkeleton class="h-10 w-40 mx-auto rounded-xl" />
      <USkeleton class="h-48 rounded-2xl" />
      <USkeleton v-for="i in 4" :key="i" class="h-16 rounded-xl" />
    </div>

    <template v-else>
      <h1 class="text-2xl sm:text-3xl font-bold text-center text-highlighted mb-8 animate-fade-in-up">
        🏆 Результаты
      </h1>

      <div v-if="results.length >= 3" class="flex items-end justify-center gap-2 sm:gap-4 mb-10 animate-fade-in-up" style="animation-delay: 80ms">
        <div class="flex flex-col items-center gap-1.5 w-24 sm:w-28">
          <img
            :src="avatarUrl(second.avatar_url, second.user_id)"
            :alt="second.display_name"
            class="size-12 sm:size-14 rounded-full object-cover border-2 border-zinc-300 dark:border-zinc-600"
          />
          <span class="text-xs font-medium text-default truncate max-w-full text-center">{{ second.display_name }}</span>
          <span class="text-sm font-bold text-highlighted tabular-nums">{{ second.score }}</span>
          <div class="w-full bg-zinc-200 dark:bg-zinc-700 rounded-t-xl flex items-end justify-center font-bold text-2xl pt-4 pb-2 h-20">
            🥈
          </div>
        </div>

        <div class="flex flex-col items-center gap-1.5 w-28 sm:w-32">
          <div class="text-2xl">👑</div>
          <img
            :src="avatarUrl(first.avatar_url, first.user_id)"
            :alt="first.display_name"
            class="size-16 sm:size-20 rounded-full object-cover border-4 border-yellow-400 shadow-lg shadow-yellow-400/20"
          />
          <span class="text-xs sm:text-sm font-semibold text-highlighted truncate max-w-full text-center">{{ first.display_name }}</span>
          <span class="text-lg font-bold text-yellow-500 tabular-nums">{{ first.score }}</span>
          <div class="w-full bg-yellow-400/30 dark:bg-yellow-400/20 rounded-t-xl flex items-end justify-center font-bold text-2xl pt-4 pb-2 h-28">
            🥇
          </div>
        </div>

        <div class="flex flex-col items-center gap-1.5 w-24 sm:w-28">
          <img
            :src="avatarUrl(third.avatar_url, third.user_id)"
            :alt="third.display_name"
            class="size-12 sm:size-14 rounded-full object-cover border-2 border-orange-300 dark:border-orange-700"
          />
          <span class="text-xs font-medium text-default truncate max-w-full text-center">{{ third.display_name }}</span>
          <span class="text-sm font-bold text-highlighted tabular-nums">{{ third.score }}</span>
          <div class="w-full bg-orange-200/50 dark:bg-orange-900/30 rounded-t-xl flex items-end justify-center font-bold text-2xl pt-4 pb-2 h-16">
            🥉
          </div>
        </div>
      </div>

      <div
        v-else-if="results.length > 0"
        class="flex flex-col items-center gap-2 py-8 mb-8 animate-fade-in-up"
        style="animation-delay: 80ms"
      >
        <div class="text-3xl">👑</div>
        <img
          :src="avatarUrl(first.avatar_url, first.user_id)"
          :alt="first.display_name"
          class="size-20 rounded-full object-cover border-4 border-yellow-400 shadow-lg shadow-yellow-400/20"
        />
        <p class="text-lg font-bold text-highlighted">{{ first.display_name }}</p>
        <p class="text-2xl font-bold text-yellow-500 tabular-nums">
          {{ first.score }} {{ ruPoints(first.score) }}
        </p>
      </div>

      <div
        class="rounded-2xl border border-default bg-elevated overflow-hidden mb-8 animate-fade-in-up"
        style="animation-delay: 160ms"
      >
        <div class="px-4 sm:px-5 py-3 border-b border-default text-sm font-semibold text-highlighted">
          Все участники
        </div>
        <div class="p-2 sm:p-3">
          <GameLeaderboardList :entries="results" :current-user-id="authStore.user?.id" />
        </div>
      </div>

      <div class="flex flex-col sm:flex-row gap-2.5 animate-fade-in-up" style="animation-delay: 240ms">
        <UButton block color="neutral" variant="outline" icon="i-lucide-home" to="/">
          На главную
        </UButton>
        <UButton
          v-if="authStore.isAuthenticated && !authStore.isGuest"
          block
          icon="i-lucide-layout-dashboard"
          to="/dashboard"
        >
          Панель управления
        </UButton>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { SessionResult } from '~/types'
import { avatarUrl } from '~/utils/avatar'

definePageMeta({ layout: 'default' })

const route = useRoute()
const api = useApi()
const authStore = useAuthStore()
const gameStore = useGameStore()

const sessionId = route.params.sessionId as string
const { loading, run } = useMinLoading()
const results = ref<SessionResult[]>([])

const first = computed(() => results.value[0] as SessionResult)
const second = computed(() => results.value[1] as SessionResult)
const third = computed(() => results.value[2] as SessionResult)

onMounted(() => {
  run(async () => {
    if (gameStore.finalLeaderboard.length > 0) {
      results.value = gameStore.finalLeaderboard.map(entry => ({
        user_id: entry.user_id,
        display_name: entry.display_name,
        avatar_url: entry.avatar_url,
        score: entry.score,
        rank: entry.rank,
        correct_answers: 0,
      }))
    }

    try {
      const apiResults = await api.get<SessionResult[]>(`/sessions/${sessionId}/results`)
      results.value = apiResults
    } catch {
      // Keep store data if API fails
    }
  })
})

onUnmounted(() => {
  gameStore.reset()
})
</script>
