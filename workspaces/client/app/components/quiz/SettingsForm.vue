<template>
  <div class="space-y-4">
    <UFormField label="Название квиза" required :error="errors.title">
      <UInput
        :model-value="modelValue.title"
        placeholder="Введите название"
        class="w-full"
        :color="errors.title ? 'error' : undefined"
        @update:model-value="update('title', $event)"
      />
    </UFormField>

    <UFormField label="Описание">
      <UTextarea
        :model-value="modelValue.description"
        placeholder="Описание (необязательно)"
        :rows="3"
        autoresize
        class="w-full"
        @update:model-value="update('description', $event)"
      />
    </UFormField>

    <UFormField label="Категория">
      <UInput
        :model-value="modelValue.category"
        placeholder="Напр.: История, Наука, Кино"
        class="w-full"
        @update:model-value="update('category', $event)"
      />
    </UFormField>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
      <UFormField label="Время на вопрос (с)" :error="errors.timePerQuestion">
        <UInputNumber
          :model-value="modelValue.timePerQuestion"
          :min="1"
          :max="300"
          class="w-full"
          @update:model-value="update('timePerQuestion', $event)"
          @blur="clampAndUpdate('timePerQuestion', 1, 300)"
        />
      </UFormField>
      <UFormField label="Показ ответов (с)" :error="errors.revealDuration">
        <UInputNumber
          :model-value="modelValue.revealDuration"
          :min="1"
          :max="120"
          class="w-full"
          @update:model-value="update('revealDuration', $event)"
          @blur="clampAndUpdate('revealDuration', 1, 120)"
        />
      </UFormField>
      <UFormField label="Показ таблицы (с)" :error="errors.leaderboardDuration">
        <UInputNumber
          :model-value="modelValue.leaderboardDuration"
          :min="1"
          :max="120"
          class="w-full"
          @update:model-value="update('leaderboardDuration', $event)"
          @blur="clampAndUpdate('leaderboardDuration', 1, 120)"
        />
      </UFormField>
    </div>

    <USwitch
      :model-value="modelValue.allowGuests"
      label="Разрешить гостей"
      @update:model-value="update('allowGuests', $event)"
    />
  </div>
</template>

<script setup lang="ts">
export interface QuizSettingsFormData {
  title: string
  description: string
  category: string
  timePerQuestion: number
  revealDuration: number
  leaderboardDuration: number
  allowGuests: boolean
}

const props = defineProps<{
  modelValue: QuizSettingsFormData
}>()

const emit = defineEmits<{
  'update:modelValue': [value: QuizSettingsFormData]
}>()

const errors = reactive<Record<string, string | undefined>>({
  title: undefined,
  timePerQuestion: undefined,
  revealDuration: undefined,
  leaderboardDuration: undefined,
})

function update<K extends keyof QuizSettingsFormData>(key: K, value: QuizSettingsFormData[K]) {
  if (key in errors) errors[key as string] = undefined
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}

function clampAndUpdate(key: 'timePerQuestion' | 'revealDuration' | 'leaderboardDuration', min: number, max: number) {
  const raw = props.modelValue[key]
  const clamped = Math.max(min, Math.min(max, raw ?? min))
  if (clamped !== raw) update(key, clamped)
}

function validate(): boolean {
  errors.title = undefined
  errors.timePerQuestion = undefined
  errors.revealDuration = undefined
  errors.leaderboardDuration = undefined
  let valid = true

  if (!props.modelValue.title.trim()) {
    errors.title = 'Название обязательно'
    valid = false
  }
  if (!props.modelValue.timePerQuestion || props.modelValue.timePerQuestion < 1) {
    errors.timePerQuestion = 'Минимум 1 секунда'
    valid = false
  }
  if (!props.modelValue.revealDuration || props.modelValue.revealDuration < 1) {
    errors.revealDuration = 'Минимум 1 секунда'
    valid = false
  }
  if (!props.modelValue.leaderboardDuration || props.modelValue.leaderboardDuration < 1) {
    errors.leaderboardDuration = 'Минимум 1 секунда'
    valid = false
  }
  return valid
}

defineExpose({ validate })
</script>
