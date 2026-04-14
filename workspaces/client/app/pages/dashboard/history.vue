<template>
  <div>
    <h1 class="text-2xl font-bold text-highlighted mb-6">История участия</h1>

    <div v-if="loading" class="space-y-2">
      <USkeleton v-for="i in 5" :key="i" class="h-20 rounded-xl" />
    </div>

    <div
      v-else-if="history.length === 0"
      class="flex flex-col items-center justify-center py-16 sm:py-20 rounded-2xl border border-dashed border-default text-muted"
    >
      <UIcon name="i-lucide-history" class="size-12 mb-3 opacity-30" />
      <p class="font-medium text-highlighted mb-1">Пока ничего нет</p>
      <p class="text-sm mb-5">Присоединитесь к игре по коду комнаты</p>
      <UButton to="/" variant="outline" color="neutral" icon="i-lucide-home" size="sm">
        На главную
      </UButton>
    </div>

    <div v-else class="space-y-2">
      <NuxtLink
        v-for="entry in history"
        :key="entry.session_id"
        :to="`/results/${entry.session_id}`"
        class="card-interactive flex items-center gap-3 sm:gap-4 rounded-xl border border-default bg-elevated px-4 py-3.5 sm:px-5 sm:py-4 hover:border-primary/40"
      >
        <div
          class="shrink-0 size-9 sm:size-10 rounded-full flex items-center justify-center font-bold text-xs sm:text-sm"
          :class="rankBadgeClass(entry.rank)"
        >
          #{{ entry.rank }}
        </div>

        <div class="flex-1 min-w-0">
          <div class="text-sm font-medium text-highlighted truncate">{{ entry.quiz_title }}</div>
          <div class="text-xs text-muted mt-0.5 flex flex-wrap gap-x-2">
            <span>{{ entry.rank }}/{{ entry.player_count }} {{ ruPlayersGenitive(entry.player_count) }}</span>
            <span class="hidden sm:inline">·</span>
            <span class="hidden sm:inline">{{ formatDate(entry.joined_at) }}</span>
          </div>
        </div>

        <div class="shrink-0 text-right">
          <div class="text-base sm:text-lg font-bold text-highlighted tabular-nums">{{ entry.score }}</div>
          <div class="text-xs text-muted">{{ ruPoints(entry.score) }}</div>
        </div>

        <UIcon name="i-lucide-chevron-right" class="size-4 text-muted shrink-0 hidden sm:block" />
      </NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ParticipationHistoryEntry } from '~/types'

definePageMeta({ layout: 'dashboard', middleware: 'auth' })

const api = useApi()

const history = ref<ParticipationHistoryEntry[]>([])
const { loading, run } = useMinLoading()

onMounted(() => {
  run(async () => {
    try {
      history.value = await api.get<ParticipationHistoryEntry[]>('/dashboard/history')
    } catch {
      history.value = []
    }
  })
})
</script>
