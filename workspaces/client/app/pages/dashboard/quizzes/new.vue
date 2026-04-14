<template>
  <div class="max-w-2xl">
    <div class="flex items-center gap-3 mb-6">
      <UButton
        variant="ghost"
        color="neutral"
        icon="i-lucide-arrow-left"
        size="sm"
        :square="true"
        @click="router.back()"
      />
      <h1 class="text-2xl font-bold text-highlighted">Создать квиз</h1>
    </div>

    <div class="rounded-2xl border border-default bg-elevated p-5 sm:p-6">
      <QuizSettingsForm ref="settingsFormRef" v-model="form" />
    </div>

    <div class="flex gap-3 mt-5">
      <UButton
        icon="i-lucide-plus"
        :loading="isSubmitting"
        @click="handleCreate"
      >
        Создать
      </UButton>
      <UButton variant="ghost" color="neutral" @click="router.back()">
        Отмена
      </UButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import QuizSettingsForm from '~/components/quiz/SettingsForm.vue'
import type { QuizSettingsFormData } from '~/components/quiz/SettingsForm.vue'
import { getErrorMessage } from '~/utils/api-error'

definePageMeta({ layout: 'dashboard', middleware: 'auth' })

const router = useRouter()
const quizStore = useQuizStore()
const toast = useToast()

const settingsFormRef = ref<InstanceType<typeof QuizSettingsForm> | null>(null)

const form = ref<QuizSettingsFormData>({
  title: '',
  description: '',
  category: '',
  timePerQuestion: 30,
  revealDuration: 5,
  leaderboardDuration: 10,
  allowGuests: true,
})

const isSubmitting = ref(false)

async function handleCreate() {
  if (!settingsFormRef.value?.validate()) return
  isSubmitting.value = true
  try {
    const quiz = await quizStore.createQuiz({
      title: form.value.title.trim(),
      description: form.value.description.trim() || null,
      category: form.value.category.trim() || null,
      time_per_question_sec: form.value.timePerQuestion,
      reveal_duration_sec: form.value.revealDuration,
      leaderboard_duration_sec: form.value.leaderboardDuration,
      allow_guests: form.value.allowGuests,
    })
    if (quiz) {
      await router.push(`/dashboard/quizzes/${quiz.id}/edit`)
    }
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  } finally {
    isSubmitting.value = false
  }
}
</script>
