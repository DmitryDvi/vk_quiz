<template>
  <div class="relative shrink-0 size-12 sm:size-14">
    <svg class="size-full -rotate-90" viewBox="0 0 56 56">
      <circle cx="28" cy="28" r="24" fill="none" stroke-width="3.5" class="stroke-elevated" />
      <circle
        cx="28" cy="28" r="24" fill="none" stroke-width="3.5"
        stroke-linecap="round"
        :class="ringClass"
        :stroke-dasharray="CIRCUMFERENCE"
        :stroke-dashoffset="dashOffset"
        style="transition: stroke-dashoffset 0.15s linear"
      />
    </svg>
    <span
      class="absolute inset-0 flex items-center justify-center text-base sm:text-lg font-bold tabular-nums"
      :class="remaining <= 5 ? 'text-red-500' : 'text-highlighted'"
    >
      <UIcon v-if="paused" name="i-lucide-pause" class="size-5 sm:size-6 text-amber-500" />
      <template v-else>{{ remaining }}</template>
    </span>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  remaining: number
  progress: number
  paused: boolean
}>()

const CIRCUMFERENCE = 2 * Math.PI * 24

const dashOffset = computed(() => CIRCUMFERENCE * (1 - props.progress))

const ringClass = computed(() => {
  if (props.paused) return 'stroke-amber-500'
  if (props.remaining <= 5) return 'stroke-red-500'
  if (props.remaining <= 10) return 'stroke-orange-500'
  return 'stroke-blue-500'
})
</script>
