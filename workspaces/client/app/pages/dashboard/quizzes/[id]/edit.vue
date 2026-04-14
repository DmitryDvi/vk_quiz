<template>
  <div class="max-w-3xl">
    <div class="flex items-center gap-3 mb-6">
      <UButton
        variant="ghost"
        color="neutral"
        icon="i-lucide-arrow-left"
        size="sm"
        :square="true"
        to="/dashboard/quizzes"
      />
      <h1 class="text-2xl font-bold text-highlighted">Редактирование</h1>
    </div>

    <div v-if="quizStore.isLoading" class="space-y-4">
      <USkeleton class="h-64 rounded-2xl" />
      <USkeleton class="h-48 rounded-2xl" />
    </div>

    <div
      v-else-if="!quiz"
      class="rounded-2xl border border-default bg-elevated p-10 text-center"
    >
      <UIcon name="i-lucide-file-question" class="size-10 text-muted mx-auto mb-3" />
      <p class="text-muted mb-4">Квиз не найден</p>
      <UButton to="/dashboard/quizzes" size="sm">К списку</UButton>
    </div>

    <template v-else>
      <div class="rounded-2xl border border-default bg-elevated p-5 sm:p-6 mb-5">
        <h2 class="text-base font-semibold text-highlighted mb-4">Настройки</h2>
        <QuizSettingsForm ref="settingsFormRef" v-model="settingsForm" />
        <div class="flex flex-wrap gap-2.5 mt-5 pt-4 border-t border-default">
          <UButton
            icon="i-lucide-save"
            size="sm"
            :loading="isSavingSettings"
            @click="handleSaveSettings"
          >
            Сохранить
          </UButton>
          <UButton
            icon="i-lucide-play"
            color="success"
            size="sm"
            :loading="isLaunching"
            @click="handleLaunch"
          >
            Запустить
          </UButton>
        </div>
      </div>

      <div class="rounded-2xl border border-default bg-elevated p-5 sm:p-6">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-base font-semibold text-highlighted">
            Вопросы
            <span class="text-muted font-normal text-xs ml-1">({{ sortedQuestions.length }})</span>
          </h2>
        </div>

        <div class="space-y-2">
          <div
            v-for="(question, idx) in sortedQuestions"
            :key="question.id"
            class="rounded-xl border border-default dark:border-zinc-700 overflow-hidden"
          >
            <div
              v-if="expandedId !== question.id"
              class="flex items-center gap-2 sm:gap-3 p-3 sm:p-4 cursor-pointer hover:bg-elevated/80 transition-colors"
              @click="expandedId = question.id"
            >
              <span class="text-muted text-xs font-mono w-5 shrink-0 text-right">{{ idx + 1 }}</span>
              <div class="flex-1 min-w-0">
                <p class="text-sm font-medium text-highlighted truncate">
                  {{ question.question_text || '(без текста)' }}
                </p>
              </div>
              <div class="hidden sm:flex items-center gap-1.5 shrink-0">
                <UBadge color="neutral" variant="subtle" size="xs">
                  {{ question.question_type === 'image' ? 'Фото' : 'Текст' }}
                </UBadge>
                <UBadge color="primary" variant="subtle" size="xs">{{ question.points }}б</UBadge>
              </div>
              <div class="flex items-center gap-0.5 shrink-0" @click.stop>
                <UButton size="xs" variant="ghost" color="neutral" icon="i-lucide-chevron-up" :disabled="idx === 0" @click="handleMoveUp(idx)" />
                <UButton size="xs" variant="ghost" color="neutral" icon="i-lucide-chevron-down" :disabled="idx === sortedQuestions.length - 1" @click="handleMoveDown(idx)" />
                <UButton size="xs" variant="ghost" color="error" icon="i-lucide-trash-2" @click="handleDeleteQuestion(question.id)" />
              </div>
            </div>

            <div v-else class="p-4 sm:p-5 bg-default/50">
              <div class="flex items-center justify-between mb-4">
                <span class="text-sm font-semibold text-highlighted">Вопрос {{ idx + 1 }}</span>
                <UButton size="xs" variant="ghost" color="neutral" icon="i-lucide-x" @click="expandedId = null" />
              </div>
              <QuizQuestionEditor
                :question="question"
                :quiz-id="quizId"
                @saved="expandedId = null"
                @cancel="expandedId = null"
              />
            </div>
          </div>

          <div
            v-if="sortedQuestions.length === 0 && expandedId !== 'new'"
            class="text-center py-10 text-muted text-sm"
          >
            <UIcon name="i-lucide-list-plus" class="size-8 mx-auto mb-2 opacity-30" />
            <p>Добавьте первый вопрос</p>
          </div>

          <div v-if="expandedId === 'new'" class="rounded-xl border border-default dark:border-zinc-700 p-4 sm:p-5 bg-default/50">
            <div class="flex items-center justify-between mb-4">
              <span class="text-sm font-semibold text-highlighted">Новый вопрос</span>
              <UButton size="xs" variant="ghost" color="neutral" icon="i-lucide-x" @click="expandedId = null" />
            </div>
            <QuizQuestionEditor
              :question="null"
              :quiz-id="quizId"
              @saved="expandedId = null"
              @cancel="expandedId = null"
            />
          </div>
        </div>

        <div class="mt-4 pt-4 border-t border-default">
          <UButton
            icon="i-lucide-plus"
            variant="outline"
            color="neutral"
            size="sm"
            :disabled="expandedId !== null"
            @click="expandedId = 'new'"
          >
            Добавить вопрос
          </UButton>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import QuizSettingsForm from '~/components/quiz/SettingsForm.vue'
import type { QuizSettingsFormData } from '~/components/quiz/SettingsForm.vue'
import { getErrorMessage } from '~/utils/api-error'

definePageMeta({ layout: 'dashboard', middleware: 'auth' })

const route = useRoute()
const router = useRouter()
const quizStore = useQuizStore()
const toast = useToast()

const quizId = route.params.id as string

const quiz = computed(() => quizStore.quiz)
const sortedQuestions = computed(() =>
  quiz.value
    ? [...quiz.value.questions].sort((a, b) => a.order_index - b.order_index)
    : [],
)

const settingsFormRef = ref<InstanceType<typeof QuizSettingsForm> | null>(null)

const settingsForm = ref<QuizSettingsFormData>({
  title: '',
  description: '',
  category: '',
  timePerQuestion: 30,
  revealDuration: 5,
  leaderboardDuration: 10,
  allowGuests: true,
})

const isSavingSettings = ref(false)
const isLaunching = ref(false)

watch(
  () => quizStore.quiz,
  (q) => {
    if (!q) return
    settingsForm.value = {
      title: q.title,
      description: q.description ?? '',
      category: q.category ?? '',
      timePerQuestion: q.time_per_question_sec,
      revealDuration: q.reveal_duration_sec,
      leaderboardDuration: q.leaderboard_duration_sec,
      allowGuests: q.allow_guests,
    }
  },
  { immediate: true },
)

async function handleSaveSettings() {
  if (!settingsFormRef.value?.validate()) return
  isSavingSettings.value = true
  try {
    await quizStore.updateQuiz(quizId, {
      title: settingsForm.value.title.trim(),
      description: settingsForm.value.description.trim() || null,
      category: settingsForm.value.category.trim() || null,
      time_per_question_sec: settingsForm.value.timePerQuestion,
      reveal_duration_sec: settingsForm.value.revealDuration,
      leaderboard_duration_sec: settingsForm.value.leaderboardDuration,
      allow_guests: settingsForm.value.allowGuests,
    })
    toast.add({ title: 'Сохранено', color: 'success' })
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  } finally {
    isSavingSettings.value = false
  }
}

async function handleLaunch() {
  if (sortedQuestions.value.length === 0) {
    toast.add({ title: 'Добавьте хотя бы один вопрос', color: 'warning' })
    return
  }
  isLaunching.value = true
  try {
    const session = await quizStore.startSession(quizId)
    if (session) {
      await router.push(`/lobby/${session.id}`)
    }
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  } finally {
    isLaunching.value = false
  }
}

const expandedId = ref<string | 'new' | null>(null)

async function handleDeleteQuestion(questionId: string) {
  if (!confirm('Удалить этот вопрос?')) return
  try {
    await quizStore.deleteQuestion(quizId, questionId)
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  }
}

async function handleMoveUp(idx: number) {
  const questions = sortedQuestions.value
  if (idx === 0) return
  const curr = questions[idx]!
  const prev = questions[idx - 1]!
  try {
    await quizStore.reorderQuestions(quizId, [
      { id: curr.id, order_index: prev.order_index },
      { id: prev.id, order_index: curr.order_index },
    ])
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  }
}

async function handleMoveDown(idx: number) {
  const questions = sortedQuestions.value
  if (idx === questions.length - 1) return
  const curr = questions[idx]!
  const next = questions[idx + 1]!
  try {
    await quizStore.reorderQuestions(quizId, [
      { id: curr.id, order_index: next.order_index },
      { id: next.id, order_index: curr.order_index },
    ])
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  }
}

onMounted(() => {
  quizStore.fetchQuiz(quizId)
})
</script>
