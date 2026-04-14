<template>
  <div class="flex-1 flex flex-col">
    <Transition name="phase" mode="out-in">
      <div :key="gameStore.phase" class="flex-1 flex flex-col">
        <template v-if="gameStore.phase === 'question' && gameStore.currentQuestion">
          <div class="flex-1 flex flex-col max-w-2xl mx-auto w-full px-4 py-6 gap-6">
            <div class="flex items-center gap-4">
              <div class="flex-1">
                <div class="flex justify-between text-xs text-muted mb-1.5">
                  <span>
                    Вопрос {{ gameStore.currentQuestion.question_index + 1 }} из
                    {{ gameStore.currentQuestion.total_questions }}
                  </span>
                  <span v-if="gameStore.isPaused" class="text-yellow-500 font-semibold">Пауза</span>
                </div>
                <div class="h-2 bg-elevated rounded-full overflow-hidden">
                  <div
                    class="h-full rounded-full transition-all duration-300"
                    :class="timerBarClass"
                    :style="{ width: `${gameStore.countdownProgress * 100}%` }"
                  />
                </div>
              </div>

              <GameCountdownRing
                :remaining="gameStore.countdownRemaining"
                :progress="gameStore.countdownProgress"
                :paused="gameStore.isPaused"
              />
            </div>

            <img
              v-if="gameStore.currentQuestion.question_type === 'image' && gameStore.currentQuestion.image_url"
              :src="gameStore.currentQuestion.image_url"
              alt="Изображение к вопросу"
              class="w-full max-h-52 object-contain rounded-xl border border-default bg-elevated"
            />

            <p class="text-xl font-semibold text-highlighted leading-snug">
              {{ gameStore.currentQuestion.question_text }}
            </p>

            <div
              class="grid gap-3"
              :class="gameStore.currentQuestion.options.length > 2 ? 'grid-cols-1 sm:grid-cols-2' : 'grid-cols-1'"
            >
              <button
                v-for="option in gameStore.currentQuestion.options"
                :key="option.id"
                class="option-card text-left px-4 py-4 rounded-xl border-2 font-medium transition-all"
                :class="optionClass(option.id)"
                :disabled="gameStore.isOrganizer || gameStore.hasAnswered || isSubmitting || gameStore.isPaused || gameStore.countdownRemaining === 0"
                @click="toggleOption(option.id)"
              >
                <span class="text-highlighted">{{ option.text }}</span>
              </button>
            </div>

            <div
              v-if="gameStore.countdownRemaining === 0 && !gameStore.hasAnswered"
              class="text-center py-2 text-red-500 font-semibold animate-slide-up"
            >
              Время вышло!
            </div>

            <template v-if="!gameStore.isOrganizer">
              <div v-if="!gameStore.hasAnswered && !isSubmitting && localSelected.length > 0 && !gameStore.isPaused && gameStore.countdownRemaining > 0" class="animate-slide-up">
                <UButton block size="lg" @click="submitAnswer">
                  Ответить
                </UButton>
                <p v-if="gameStore.currentQuestion.answer_mode === 'multiple'" class="text-xs text-center text-muted mt-2">
                  Можно выбрать несколько вариантов
                </p>
              </div>

              <div
                v-else-if="isSubmitting"
                class="flex items-center justify-center gap-2 py-2 text-muted font-medium animate-slide-up"
              >
                <UIcon name="i-lucide-loader-circle" class="size-5 animate-spin" />
                Отправка...
              </div>

              <div
                v-else-if="gameStore.hasAnswered"
                class="flex items-center justify-center gap-2 py-2 text-green-600 dark:text-green-400 font-medium animate-slide-up"
              >
                <UIcon name="i-lucide-check-circle" class="size-5" />
                Ответ отправлен
              </div>
            </template>

            <div
              v-else
              class="flex items-center justify-center gap-2 py-2 text-muted text-sm animate-slide-up"
            >
              <UIcon name="i-lucide-eye" class="size-4 opacity-60" />
              Ответы отправляют только участники
            </div>
          </div>
        </template>

        <template v-else-if="gameStore.phase === 'reveal' && gameStore.currentQuestion">
          <div class="flex-1 flex flex-col max-w-2xl mx-auto w-full px-4 py-6 gap-6">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-muted uppercase tracking-wide">Правильный ответ</span>
              <GameCountdownRing
                :remaining="gameStore.countdownRemaining"
                :progress="gameStore.countdownProgress"
                :paused="gameStore.isPaused"
              />
            </div>

            <img
              v-if="gameStore.currentQuestion.question_type === 'image' && gameStore.currentQuestion.image_url"
              :src="gameStore.currentQuestion.image_url"
              alt="Изображение к вопросу"
              class="w-full max-h-52 object-contain rounded-xl border border-default bg-elevated"
            />

            <p class="text-lg font-semibold text-highlighted leading-snug">
              {{ gameStore.currentQuestion.question_text }}
            </p>

            <div
              class="grid gap-3"
              :class="gameStore.currentQuestion.options.length > 2 ? 'grid-cols-1 sm:grid-cols-2' : 'grid-cols-1'"
            >
              <div
                v-for="option in gameStore.currentQuestion.options"
                :key="option.id"
                class="rounded-xl border-2 font-medium transition-all overflow-hidden"
                :class="revealOptionClass(option.id)"
              >
                <div class="flex items-center justify-between px-4 py-4">
                  <span>{{ option.text }}</span>
                  <div class="flex items-center gap-2 shrink-0 ml-2">
                    <span
                      v-if="hasStats"
                      class="text-xs tabular-nums opacity-70"
                    >{{ gameStore.answerStats[option.id] ?? 0 }}</span>
                    <UIcon
                      v-if="gameStore.selectedOptionIds.includes(option.id)"
                      name="i-lucide-user-check"
                      class="size-4 opacity-80"
                    />
                    <UIcon
                      v-if="gameStore.correctOptionIds.includes(option.id)"
                      name="i-lucide-check"
                      class="size-4 text-green-600 dark:text-green-400"
                    />
                  </div>
                </div>
                <div v-if="hasStats" class="h-1 bg-elevated">
                  <div
                    class="h-full transition-all duration-500"
                    :class="gameStore.correctOptionIds.includes(option.id) ? 'bg-green-500' : 'bg-accented'"
                    :style="{ width: `${statPercent(option.id)}%` }"
                  />
                </div>
              </div>
            </div>
          </div>
        </template>

        <template v-else-if="gameStore.phase === 'leaderboard'">
          <div class="flex-1 flex flex-col max-w-xl mx-auto w-full px-4 py-6 gap-6">
            <div class="flex items-center justify-between">
              <h2 class="text-2xl font-bold text-highlighted">Таблица лидеров</h2>
              <GameCountdownRing
                :remaining="gameStore.countdownRemaining"
                :progress="gameStore.countdownProgress"
                :paused="gameStore.isPaused"
              />
            </div>

            <GameLeaderboardList
              :entries="gameStore.leaderboard"
              :current-user-id="authStore.user?.id"
            />
          </div>
        </template>

        <template v-else>
          <div class="flex-1 flex flex-col items-center justify-center gap-4 text-muted">
            <UIcon name="i-lucide-loader-circle" class="size-10 animate-spin" />
            <p>Загрузка...</p>
          </div>
        </template>
      </div>
    </Transition>

    <div
      v-if="gameStore.isOrganizer"
      class="sticky bottom-6 flex justify-center pointer-events-none"
    >
      <div class="flex items-center gap-2 bg-default/90 backdrop-blur border border-default rounded-full px-4 py-2 shadow-xl pointer-events-auto">
        <UButton
          size="sm"
          color="neutral"
          variant="ghost"
          icon="i-lucide-skip-forward"
          @click="gameStore.skip()"
        >
          Пропустить
        </UButton>

        <div class="w-px h-5 bg-border" />

        <UButton
          size="sm"
          color="neutral"
          variant="ghost"
          :icon="gameStore.isPaused ? 'i-lucide-play' : 'i-lucide-pause'"
          @click="gameStore.isPaused ? gameStore.resumeGame() : gameStore.pauseGame()"
        >
          {{ gameStore.isPaused ? 'Продолжить' : 'Пауза' }}
        </UButton>

        <div class="w-px h-5 bg-border" />

        <UButton
          size="sm"
          color="error"
          variant="ghost"
          icon="i-lucide-flag"
          @click="confirmEndVisible = true"
        >
          Завершить
        </UButton>
      </div>
    </div>

    <UModal v-model:open="confirmEndVisible" title="Завершить квиз?">
      <template #body>
        <p class="text-muted text-sm">
          Квиз будет завершён досрочно. Это действие необратимо.
        </p>
      </template>
      <template #footer>
        <UButton color="neutral" variant="outline" @click="confirmEndVisible = false">Отмена</UButton>
        <UButton color="error" @click="handleEndQuiz">Завершить</UButton>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import type { QuizSession } from '~/types'

definePageMeta({ layout: 'default' })

const route = useRoute()
const router = useRouter()
const api = useApi()
const gameStore = useGameStore()
const authStore = useAuthStore()
const toast = useToast()

const sessionId = route.params.sessionId as string
const confirmEndVisible = ref(false)
const localSelected = ref<string[]>([])
const isSubmitting = ref(false)

const hasStats = computed(() => Object.keys(gameStore.answerStats).length > 0)

const timerBarClass = computed(() => {
  if (gameStore.isPaused) return 'bg-yellow-500'
  if (gameStore.countdownRemaining <= 5) return 'bg-red-500'
  if (gameStore.countdownRemaining <= 10) return 'bg-orange-500'
  return 'bg-[#0077FF]'
})

onMounted(async () => {
  if (!gameStore.isConnected || gameStore.sessionId !== sessionId) {
    let isOrganizer = false
    try {
      const session = await api.get<QuizSession>(`/sessions/${sessionId}`)
      isOrganizer = session.organizer_id === authStore.user?.id
    } catch { /* proceed with false */ }
    gameStore.connect(sessionId, isOrganizer)
  }
})

watch(() => gameStore.phase, (phase) => {
  if (phase === 'finished') {
    router.replace(`/results/${sessionId}`)
  }
})

watch(() => gameStore.hasAnswered, (answered) => {
  if (answered) {
    const wasSubmitting = isSubmitting.value
    isSubmitting.value = false
    if (gameStore.selectedOptionIds.length > 0) {
      localSelected.value = [...gameStore.selectedOptionIds]
    }
    if (wasSubmitting) {
      toast.add({ title: 'Ответ принят', color: 'success', icon: 'i-lucide-check-circle' })
    }
  }
})

watch(() => gameStore.lastError, (error) => {
  if (error) {
    isSubmitting.value = false
    toast.add({ title: 'Ошибка', description: error, color: 'error' })
  }
})

watch(() => gameStore.currentQuestion?.question_id, () => {
  localSelected.value = []
  isSubmitting.value = false
})

function toggleOption(optionId: string) {
  if (gameStore.isOrganizer || gameStore.hasAnswered || isSubmitting.value || gameStore.isPaused || gameStore.countdownRemaining === 0) return
  const q = gameStore.currentQuestion
  if (!q) return

  if (q.answer_mode === 'single') {
    localSelected.value = localSelected.value[0] === optionId ? [] : [optionId]
  } else {
    const idx = localSelected.value.indexOf(optionId)
    if (idx === -1) {
      localSelected.value = [...localSelected.value, optionId]
    } else {
      localSelected.value = localSelected.value.filter(id => id !== optionId)
    }
  }
}

function submitAnswer() {
  const q = gameStore.currentQuestion
  if (!q || gameStore.isOrganizer || localSelected.value.length === 0 || isSubmitting.value) return
  isSubmitting.value = true
  gameStore.submitAnswer(q.question_id, localSelected.value)
}

function optionClass(optionId: string): string {
  if (gameStore.isOrganizer) {
    return 'border-default bg-elevated cursor-default'
  }

  if (gameStore.hasAnswered || isSubmitting.value) {
    if (localSelected.value.includes(optionId)) {
      return 'border-[#0077FF] bg-[#0077FF]/10 text-highlighted cursor-default'
    }
    return 'border-default bg-elevated opacity-60 cursor-default'
  }

  if (localSelected.value.includes(optionId)) {
    return 'border-[#0077FF] bg-[#0077FF]/10 text-highlighted'
  }

  return 'border-default bg-elevated hover:border-[#0077FF]/50 hover:bg-accented cursor-pointer'
}

function revealOptionClass(optionId: string): string {
  const isCorrect = gameStore.correctOptionIds.includes(optionId)
  const wasSelected = gameStore.selectedOptionIds.includes(optionId)

  if (isCorrect) return 'border-green-500 bg-green-500/10 text-green-700 dark:text-green-300'
  if (wasSelected) return 'border-red-500 bg-red-500/10 text-red-700 dark:text-red-300'
  return 'border-default bg-elevated opacity-50'
}

function statPercent(optionId: string): number {
  const total = Object.values(gameStore.answerStats).reduce((a, b) => a + b, 0)
  if (total === 0) return 0
  return Math.round(((gameStore.answerStats[optionId] ?? 0) / total) * 100)
}

function handleEndQuiz() {
  confirmEndVisible.value = false
  gameStore.endQuiz()
}

onUnmounted(() => {
  if (gameStore.phase !== 'finished') {
    gameStore.disconnect()
  }
})
</script>

<style scoped>
.option-card:disabled {
  cursor: default;
}
</style>
