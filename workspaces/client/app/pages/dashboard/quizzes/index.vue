<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-highlighted">Мои квизы</h1>
      <UButton to="/dashboard/quizzes/new" icon="i-lucide-plus" size="sm">Создать</UButton>
    </div>

    <div v-if="loading" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-3 sm:gap-4">
      <USkeleton v-for="i in 6" :key="i" class="h-56 rounded-2xl" />
    </div>

    <div
      v-else-if="quizzes.length === 0"
      class="flex flex-col items-center justify-center py-16 sm:py-20 rounded-2xl border border-dashed border-default text-muted"
    >
      <UIcon name="i-lucide-clipboard-list" class="size-12 mb-3 opacity-30" />
      <p class="font-medium text-highlighted mb-1">Нет квизов</p>
      <p class="text-sm mb-5">Создайте первый!</p>
      <UButton to="/dashboard/quizzes/new" icon="i-lucide-plus" size="sm">Создать квиз</UButton>
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-3 sm:gap-4 stagger">
      <div
        v-for="quiz in quizzes"
        :key="quiz.id"
        class="card-interactive rounded-2xl border border-default bg-elevated p-5 flex flex-col gap-3 hover:border-primary/40 animate-fade-in-up"
      >
        <div>
          <h3 class="font-semibold text-highlighted leading-snug truncate">{{ quiz.title }}</h3>
          <p v-if="quiz.description" class="text-sm text-muted mt-1 line-clamp-2 leading-relaxed">
            {{ quiz.description }}
          </p>
        </div>

        <div class="flex flex-wrap gap-1.5">
          <UBadge v-if="quiz.category" :label="quiz.category" color="neutral" variant="subtle" size="sm" />
          <UBadge v-if="quiz.allow_guests" label="Гости" color="success" variant="subtle" size="sm" />
        </div>

        <div class="flex items-center gap-3 text-xs text-muted">
          <span class="flex items-center gap-1">
            <UIcon name="i-lucide-help-circle" class="size-3.5" />
            {{ quiz.question_count }} {{ ruQuestions(quiz.question_count) }}
          </span>
          <span>·</span>
          <span class="flex items-center gap-1">
            <UIcon name="i-lucide-play" class="size-3.5" />
            {{ quiz.session_count }} {{ ruSessions(quiz.session_count) }}
          </span>
        </div>

        <div class="text-xs text-muted">
          {{ formatDate(quiz.created_at) }}
        </div>

        <div class="flex items-center gap-2 mt-auto pt-3 border-t border-default">
          <UButton
            :to="`/dashboard/quizzes/${quiz.id}/edit`"
            size="xs"
            variant="outline"
            color="neutral"
            icon="i-lucide-pencil"
            class="flex-1 justify-center"
          >
            Редактировать
          </UButton>
          <UButton
            size="xs"
            icon="i-lucide-play"
            :loading="launchingId === quiz.id"
            :disabled="launchingId !== null"
            @click="launchQuiz(quiz.id)"
          >
            Старт
          </UButton>
          <UButton
            size="xs"
            variant="ghost"
            color="error"
            icon="i-lucide-trash-2"
            :square="true"
            @click="confirmDelete(quiz.id)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { QuizWithStats } from '~/types'
import { getErrorMessage } from '~/utils/api-error'

definePageMeta({ layout: 'dashboard', middleware: 'auth' })

const api = useApi()
const quizStore = useQuizStore()
const router = useRouter()
const toast = useToast()

const quizzes = ref<QuizWithStats[]>([])
const { loading, run } = useMinLoading()
const launchingId = ref<string | null>(null)

onMounted(() => {
  run(async () => {
    try {
      quizzes.value = await api.get<QuizWithStats[]>('/dashboard/my-quizzes')
    } catch {
      quizzes.value = []
    }
  })
})

async function launchQuiz(id: string) {
  launchingId.value = id
  try {
    const session = await quizStore.startSession(id)
    await router.push(`/lobby/${session.id}`)
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  } finally {
    launchingId.value = null
  }
}

async function confirmDelete(id: string) {
  if (!window.confirm('Удалить этот квиз? Это действие нельзя отменить.')) return
  try {
    await quizStore.deleteQuiz(id)
    quizzes.value = quizzes.value.filter(q => q.id !== id)
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  }
}
</script>
