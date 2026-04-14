export function useCountdown() {
  const remaining = ref(0)
  const total = ref(0)
  const isRunning = ref(false)
  let intervalId: ReturnType<typeof setInterval> | null = null

  const progress = computed(() => {
    if (total.value <= 0) return 0
    return remaining.value / total.value
  })

  function start(startedAt: string, durationSec: number) {
    stop()
    total.value = Math.ceil(durationSec)
    isRunning.value = true
    const startTime = new Date(startedAt).getTime()
    const endTime = startTime + durationSec * 1000

    function tick() {
      const left = Math.min(total.value, Math.max(0, Math.round((endTime - Date.now()) / 1000)))
      remaining.value = left
      if (left <= 0) stop()
    }

    tick()
    intervalId = setInterval(tick, 100)
  }

  function startLocal(durationSec: number) {
    start(new Date().toISOString(), durationSec)
  }

  function pause(remainingSec: number) {
    if (intervalId) {
      clearInterval(intervalId)
      intervalId = null
    }
    remaining.value = Math.ceil(remainingSec)
    isRunning.value = false
  }

  function resume(startedAt: string, remainingSec: number) {
    start(startedAt, remainingSec)
  }

  function stop() {
    if (intervalId) {
      clearInterval(intervalId)
      intervalId = null
    }
    isRunning.value = false
    remaining.value = 0
  }

  if (getCurrentInstance()) {
    onBeforeUnmount(() => stop())
  }

  return {
    remaining: readonly(remaining),
    total: readonly(total),
    isRunning: readonly(isRunning),
    progress,
    start,
    startLocal,
    pause,
    resume,
    stop,
  }
}
