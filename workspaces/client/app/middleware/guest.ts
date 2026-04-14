export default defineNuxtRouteMiddleware(async () => {
  const authStore = useAuthStore()
  await authStore.init()

  if (authStore.isAuthenticated && !authStore.isGuest) {
    return navigateTo('/dashboard')
  }
})
