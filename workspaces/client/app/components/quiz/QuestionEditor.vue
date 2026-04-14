<template>
  <div class="space-y-4">
    <UFormField label="Текст вопроса" required>
      <UTextarea
        v-model="form.question_text"
        placeholder="Введите текст вопроса"
        :rows="2"
        autoresize
        class="w-full"
      />
    </UFormField>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <UFormField label="Тип вопроса">
        <USelect
          v-model="form.question_type"
          :items="questionTypeItems"
          class="w-full"
        />
      </UFormField>
      <UFormField label="Режим ответа">
        <USelect
          v-model="form.answer_mode"
          :items="answerModeItems"
          class="w-full"
        />
      </UFormField>
    </div>

    <div v-if="form.question_type === 'image'" class="space-y-2">
      <label class="block text-sm font-medium text-default">Изображение</label>
      <div
        v-if="form.image_url"
        class="rounded-xl overflow-hidden border border-default bg-elevated"
      >
        <img :src="form.image_url" alt="" class="max-h-48 w-full object-contain" />
      </div>
      <div class="flex gap-2">
        <UButton
          variant="outline"
          color="neutral"
          icon="i-lucide-image"
          size="xs"
          :loading="isUploadingImage"
          @click="triggerFileUpload"
        >
          {{ form.image_url ? 'Изменить' : 'Загрузить' }}
        </UButton>
        <UButton
          v-if="form.image_url"
          variant="ghost"
          color="error"
          icon="i-lucide-trash-2"
          size="xs"
          @click="form.image_url = null"
        />
      </div>
      <input ref="fileInputRef" type="file" accept="image/*" class="hidden" @change="handleImageUpload" />
    </div>

    <UFormField label="Баллы">
      <UInputNumber
        v-model="form.points"
        :min="1"
        :max="10000"
        class="w-full sm:w-40"
        @blur="form.points = Math.max(1, Math.min(10000, form.points ?? 1))"
      />
    </UFormField>

    <div>
      <label class="block text-sm font-medium text-default mb-2">
        Варианты ответов
        <span class="text-muted font-normal text-xs ml-1">
          {{ form.answer_mode === 'single' ? '(один правильный)' : '(несколько)' }}
        </span>
      </label>
      <div class="space-y-2">
        <div v-for="(option, oIdx) in options" :key="oIdx" class="flex items-center gap-2">
          <UCheckbox
            :model-value="option.is_correct"
            :color="option.is_correct ? 'primary' : 'neutral'"
            @update:model-value="(val) => handleOptionCorrectChange(oIdx, !!val)"
          />
          <UInput
            v-model="option.text"
            :placeholder="`Вариант ${oIdx + 1}`"
            class="flex-1"
            size="sm"
          />
          <UButton
            size="xs"
            variant="ghost"
            color="error"
            icon="i-lucide-trash-2"
            :square="true"
            :disabled="options.length <= 2"
            @click="handleRemoveOption(oIdx)"
          />
        </div>
      </div>
      <UButton
        class="mt-2"
        size="xs"
        variant="ghost"
        color="neutral"
        icon="i-lucide-plus"
        :disabled="options.length >= 8"
        @click="handleAddOption"
      >
        Добавить вариант
      </UButton>
    </div>

    <div class="flex gap-2.5 pt-3 border-t border-default">
      <UButton icon="i-lucide-save" size="sm" :loading="isSaving" @click="handleSave">
        Сохранить
      </UButton>
      <UButton size="sm" variant="ghost" color="neutral" @click="emit('cancel')">
        Отмена
      </UButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Question } from '~/types'
import { getErrorMessage } from '~/utils/api-error'

const props = defineProps<{
  question: Question | null
  quizId: string
}>()

const emit = defineEmits<{
  saved: []
  cancel: []
}>()

const quizStore = useQuizStore()
const api = useApi()
const toast = useToast()

const questionTypeItems = [
  { label: 'Текст', value: 'text' },
  { label: 'Изображение', value: 'image' },
]

const answerModeItems = [
  { label: 'Один ответ', value: 'single' },
  { label: 'Несколько ответов', value: 'multiple' },
]

const form = reactive({
  question_text: '',
  question_type: 'text' as 'text' | 'image',
  image_url: null as string | null,
  answer_mode: 'single' as 'single' | 'multiple',
  points: 1000,
})

const options = ref<{ text: string; is_correct: boolean }[]>([
  { text: '', is_correct: true },
  { text: '', is_correct: false },
])

const isSaving = ref(false)
const isUploadingImage = ref(false)
const fileInputRef = ref<HTMLInputElement | null>(null)

function initFromQuestion(q: Question | null) {
  if (q) {
    form.question_text = q.question_text
    form.question_type = q.question_type
    form.image_url = q.image_url
    form.answer_mode = q.answer_mode
    form.points = q.points
    options.value = [...q.options]
      .sort((a, b) => a.order_index - b.order_index)
      .map(o => ({ text: o.option_text, is_correct: o.is_correct }))
  } else {
    form.question_text = ''
    form.question_type = 'text'
    form.image_url = null
    form.answer_mode = 'single'
    form.points = 1000
    options.value = [
      { text: '', is_correct: true },
      { text: '', is_correct: false },
    ]
  }
}

initFromQuestion(props.question)

watch(() => props.question, (q) => initFromQuestion(q))

function handleOptionCorrectChange(idx: number, value: boolean) {
  if (form.answer_mode === 'single') {
    if (value) {
      options.value.forEach((o, i) => { o.is_correct = i === idx })
    }
  } else {
    options.value[idx]!.is_correct = value
  }
}

watch(() => form.answer_mode, (mode) => {
  if (mode === 'single') {
    const firstCorrect = options.value.findIndex(o => o.is_correct)
    options.value.forEach((o, i) => {
      o.is_correct = i === (firstCorrect >= 0 ? firstCorrect : 0)
    })
  }
})

function handleAddOption() {
  if (options.value.length >= 8) return
  options.value.push({ text: '', is_correct: false })
}

function handleRemoveOption(idx: number) {
  if (options.value.length <= 2) return
  options.value.splice(idx, 1)
}

function triggerFileUpload() {
  fileInputRef.value?.click()
}

async function handleImageUpload(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  isUploadingImage.value = true
  try {
    const { url } = await api.upload(file)
    form.image_url = url
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  } finally {
    isUploadingImage.value = false
    if (target) target.value = ''
  }
}

function validate(): string | null {
  if (!form.question_text.trim()) {
    return 'Введите текст вопроса'
  }
  if (form.question_type === 'image' && !form.image_url) {
    return 'Загрузите изображение для вопроса'
  }
  const filledOptions = options.value.filter(o => o.text.trim())
  if (filledOptions.length < 2) {
    return 'Заполните как минимум 2 варианта ответа'
  }
  const hasBlank = options.value.some(o => !o.text.trim())
  if (hasBlank) {
    return 'Все варианты ответа должны быть заполнены'
  }
  if (!options.value.some(o => o.is_correct)) {
    return 'Отметьте хотя бы один правильный ответ'
  }
  return null
}

async function handleSave() {
  const error = validate()
  if (error) {
    toast.add({ title: 'Проверьте форму', description: error, color: 'warning' })
    return
  }

  const data = {
    question_type: form.question_type,
    question_text: form.question_text.trim(),
    image_url: form.question_type === 'image' ? form.image_url : null,
    answer_mode: form.answer_mode,
    points: form.points || 1000,
    options: options.value.map(o => ({ text: o.text.trim(), is_correct: o.is_correct })),
  }
  isSaving.value = true
  try {
    if (props.question) {
      await quizStore.updateQuestion(props.quizId, props.question.id, data)
    } else {
      await quizStore.addQuestion(props.quizId, data)
    }
    toast.add({ title: props.question ? 'Вопрос обновлён' : 'Вопрос добавлен', color: 'success' })
    emit('saved')
  } catch (e) {
    toast.add({ title: 'Ошибка', description: getErrorMessage(e), color: 'error' })
  } finally {
    isSaving.value = false
  }
}
</script>
