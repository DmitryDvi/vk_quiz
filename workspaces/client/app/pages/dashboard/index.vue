<template>
  <div>
    <div class="mb-8">
      <h1 class="text-2xl sm:text-3xl font-bold text-highlighted">
        {{ greeting.greeting }}
      </h1>
      <p class="text-muted mt-1 text-sm sm:text-base">{{ greeting.tagline }}</p>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 sm:gap-4 mb-8">
      <div class="rounded-2xl bg-blue-500/10 dark:bg-blue-500/10 border border-blue-500/20 p-5">
        <div class="flex items-center gap-3 mb-3">
          <div class="flex items-center justify-center size-9 rounded-xl bg-blue-500/15">
            <UIcon name="i-lucide-clipboard-list" class="size-5 text-blue-600 dark:text-blue-400" />
          </div>
        </div>
        <div class="min-h-9">
          <USkeleton v-if="loading" class="h-8 w-12 rounded-lg" />
          <div v-else class="text-2xl sm:text-3xl font-bold text-highlighted">{{ quizzes.length }}</div>
        </div>
        <div class="text-xs sm:text-sm text-muted mt-0.5">{{ ruQuizCreatedLabel(quizzes.length) }}</div>
      </div>

      <div class="rounded-2xl bg-green-500/10 dark:bg-green-500/10 border border-green-500/20 p-5">
        <div class="flex items-center gap-3 mb-3">
          <div class="flex items-center justify-center size-9 rounded-xl bg-green-500/15">
            <UIcon name="i-lucide-play" class="size-5 text-green-600 dark:text-green-400" />
          </div>
        </div>
        <div class="min-h-9">
          <USkeleton v-if="loading" class="h-8 w-12 rounded-lg" />
          <div v-else class="text-2xl sm:text-3xl font-bold text-highlighted">{{ history.length }}</div>
        </div>
        <div class="text-xs sm:text-sm text-muted mt-0.5">{{ ruQuizPlayedLabel(history.length) }}</div>
      </div>

      <div class="rounded-2xl bg-amber-500/10 dark:bg-amber-500/10 border border-amber-500/20 p-5">
        <div class="flex items-center gap-3 mb-3">
          <div class="flex items-center justify-center size-9 rounded-xl bg-amber-500/15">
            <UIcon name="i-lucide-trophy" class="size-5 text-amber-600 dark:text-amber-400" />
          </div>
        </div>
        <div class="min-h-9">
          <USkeleton v-if="loading" class="h-8 w-12 rounded-lg" />
          <div v-else class="text-2xl sm:text-3xl font-bold text-highlighted">
            {{ bestRank !== null ? `#${bestRank}` : '—' }}
          </div>
        </div>
        <div class="text-xs sm:text-sm text-muted mt-0.5">Лучшее место</div>
      </div>
    </div>

    <div class="flex flex-wrap gap-2.5 mb-8">
      <UButton to="/dashboard/quizzes/new" icon="i-lucide-plus" size="sm">
        Создать квиз
      </UButton>
      <UButton to="/" icon="i-lucide-users" variant="outline" color="neutral" size="sm">
        Присоединиться
      </UButton>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 lg:gap-8">
      <section>
        <div class="flex items-center justify-between mb-3">
          <h2 class="text-base sm:text-lg font-semibold text-highlighted">Последние квизы</h2>
          <NuxtLink to="/dashboard/quizzes" class="text-xs sm:text-sm text-primary hover:underline">
            Все →
          </NuxtLink>
        </div>
        <div v-if="loading" class="space-y-2">
          <USkeleton v-for="i in 3" :key="i" class="h-16 rounded-xl" />
        </div>
        <div
          v-else-if="quizzes.length === 0"
          class="flex flex-col items-center justify-center py-12 rounded-2xl border border-dashed border-default text-muted"
        >
          <UIcon name="i-lucide-file-question" class="size-8 mb-2 opacity-40" />
          <p class="text-sm mb-2">Квизов пока нет</p>
          <UButton to="/dashboard/quizzes/new" variant="link" size="xs">
            Создать первый
          </UButton>
        </div>
        <div v-else class="space-y-2">
          <NuxtLink
            v-for="quiz in recentQuizzes"
            :key="quiz.id"
            :to="`/dashboard/quizzes/${quiz.id}/edit`"
            class="card-interactive flex items-center justify-between rounded-xl px-4 py-3 border border-default bg-elevated hover:border-primary/40"
          >
            <div class="min-w-0">
              <div class="text-sm font-medium text-highlighted truncate">{{ quiz.title }}</div>
              <div class="text-xs text-muted mt-0.5">
                {{ quiz.question_count }} {{ ruQuestions(quiz.question_count) }} ·
                {{ quiz.session_count }} {{ ruSessions(quiz.session_count) }}
              </div>
            </div>
            <UIcon name="i-lucide-chevron-right" class="size-4 text-muted shrink-0 ml-3" />
          </NuxtLink>
        </div>
      </section>

      <section>
        <div class="flex items-center justify-between mb-3">
          <h2 class="text-base sm:text-lg font-semibold text-highlighted">Последние игры</h2>
          <NuxtLink to="/dashboard/history" class="text-xs sm:text-sm text-primary hover:underline">
            Все →
          </NuxtLink>
        </div>
        <div v-if="loading" class="space-y-2">
          <USkeleton v-for="i in 3" :key="i" class="h-16 rounded-xl" />
        </div>
        <div
          v-else-if="history.length === 0"
          class="flex flex-col items-center justify-center py-12 rounded-2xl border border-dashed border-default text-muted"
        >
          <UIcon name="i-lucide-history" class="size-8 mb-2 opacity-40" />
          <p class="text-sm mb-2">Вы ещё не участвовали в квизах</p>
          <UButton to="/" variant="link" size="xs">
            Присоединиться
          </UButton>
        </div>
        <div v-else class="space-y-2">
          <NuxtLink
            v-for="entry in recentHistory"
            :key="entry.session_id"
            :to="`/results/${entry.session_id}`"
            class="card-interactive flex items-center justify-between rounded-xl px-4 py-3 border border-default bg-elevated hover:border-primary/40"
          >
            <div class="min-w-0">
              <div class="text-sm font-medium text-highlighted truncate">{{ entry.quiz_title }}</div>
              <div class="text-xs text-muted mt-0.5">
                {{ entry.score }} {{ ruPoints(entry.score) }} · #{{ entry.rank }} из
                {{ entry.player_count }} {{ ruPlayersGenitive(entry.player_count) }}
              </div>
            </div>
            <UIcon name="i-lucide-chevron-right" class="size-4 text-muted shrink-0 ml-3" />
          </NuxtLink>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { QuizWithStats, ParticipationHistoryEntry } from '~/types'

definePageMeta({ layout: 'dashboard', middleware: 'auth' })

const api = useApi()
const authStore = useAuthStore()

const firstName = computed(() => authStore.user?.display_name?.split(' ')[0] ?? '')
const greeting = getDashboardGreeting(firstName.value)

const quizzes = ref<QuizWithStats[]>([])
const history = ref<ParticipationHistoryEntry[]>([])
const { loading, run } = useMinLoading()

const recentQuizzes = computed(() => quizzes.value.slice(0, 3))
const recentHistory = computed(() => history.value.slice(0, 3))

const bestRank = computed((): number | null => {
  if (!history.value.length) return null
  return Math.min(...history.value.map(h => h.rank))
})

onMounted(() => {
  run(async () => {
    try {
      const [q, h] = await Promise.all([
        api.get<QuizWithStats[]>('/dashboard/my-quizzes'),
        api.get<ParticipationHistoryEntry[]>('/dashboard/history'),
      ])
      quizzes.value = q
      history.value = h
    } catch {
      // empty states will show
    }
  })
})
</script>
