<template>
  <div>
    <h1 class="text-2xl font-bold text-highlighted mb-6">Созданные лобби</h1>

    <div v-if="loading" class="space-y-2">
      <USkeleton v-for="i in 5" :key="i" class="h-20 rounded-xl" />
    </div>

    <div
      v-else-if="sessions.length === 0"
      class="flex flex-col items-center justify-center py-16 sm:py-20 rounded-2xl border border-dashed border-default text-muted"
    >
      <UIcon name="i-lucide-radio" class="size-12 mb-3 opacity-30" />
      <p class="font-medium text-highlighted mb-1">Нет активных лобби</p>
      <p class="text-sm mb-5">Запустите квиз, чтобы создать лобби</p>
      <UButton to="/dashboard/quizzes" variant="outline" color="neutral" icon="i-lucide-list" size="sm">
        Мои квизы
      </UButton>
    </div>

    <div v-else class="space-y-2">
      <NuxtLink
        v-for="session in sessions"
        :key="session.id"
        :to="session.status === 'finished' ? `/results/${session.id}` : `/lobby/${session.id}`"
        class="card-interactive flex items-center gap-3 sm:gap-4 rounded-xl border border-default bg-elevated px-4 py-3.5 sm:px-5 sm:py-4 hover:border-primary/40"
      >
        <div
          class="shrink-0 size-9 sm:size-10 rounded-full flex items-center justify-center"
          :class="{
            'bg-green-500/15': session.status === 'active',
            'bg-amber-500/15': session.status === 'waiting',
            'bg-neutral-500/15': session.status === 'finished',
          }"
        >
          <UIcon
            :name="session.status === 'active' ? 'i-lucide-play' : session.status === 'waiting' ? 'i-lucide-clock' : 'i-lucide-check'"
            class="size-5"
            :class="{
              'text-green-600 dark:text-green-400': session.status === 'active',
              'text-amber-600 dark:text-amber-400': session.status === 'waiting',
              'text-neutral-500': session.status === 'finished',
            }"
          />
        </div>

        <div class="flex-1 min-w-0">
          <div class="text-sm font-medium text-highlighted truncate">{{ session.quiz_title }}</div>
          <div class="text-xs text-muted mt-0.5 flex flex-wrap items-center gap-x-2">
            <span class="font-mono tracking-wider">{{ session.room_code }}</span>
            <span>·</span>
            <span>{{ session.player_count }} {{ ruPlayers(session.player_count) }}</span>
            <span class="hidden sm:inline">·</span>
            <span class="hidden sm:inline">{{ formatDate(session.created_at) }}</span>
          </div>
        </div>

        <UBadge
          :color="session.status === 'active' ? 'success' : session.status === 'waiting' ? 'warning' : 'neutral'"
          variant="subtle"
          size="sm"
          class="shrink-0"
        >
          {{ session.status === 'active' ? 'Идёт' : session.status === 'waiting' ? 'Ожидание' : 'Завершён' }}
        </UBadge>

        <UIcon name="i-lucide-chevron-right" class="size-4 text-muted shrink-0 hidden sm:block" />
      </NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ActiveSession } from '~/types'

definePageMeta({ layout: 'dashboard', middleware: 'auth' })

const api = useApi()

const sessions = ref<ActiveSession[]>([])
const { loading, run } = useMinLoading()

onMounted(() => {
  run(async () => {
    try {
      sessions.value = await api.get<ActiveSession[]>('/dashboard/active-sessions')
    } catch {
      sessions.value = []
    }
  })
})
</script>
