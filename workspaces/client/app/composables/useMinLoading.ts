const MIN_LOADING_MS = 400

/**
 * Wraps async data fetching so the loading flag stays `true`
 * for at least `MIN_LOADING_MS`, preventing a skeleton "flash"
 * when the network responds instantly.
 *
 * Returns a reactive `loading` ref and a `run` helper.
 * Call `run(asyncFn)` inside `onMounted`.
 */
export function useMinLoading(initialValue = true) {
  const loading = ref(initialValue)

  async function run(fn: () => Promise<void>) {
    loading.value = true
    const start = Date.now()
    try {
      await fn()
    } finally {
      const elapsed = Date.now() - start
      const remaining = MIN_LOADING_MS - elapsed
      if (remaining > 0) {
        await new Promise(resolve => setTimeout(resolve, remaining))
      }
      loading.value = false
    }
  }

  return { loading, run }
}
