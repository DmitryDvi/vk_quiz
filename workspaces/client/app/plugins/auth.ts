export default defineNuxtPlugin({
  name: 'auth-init',
  dependsOn: ['pinia'],
  async setup() {
    const authStore = useAuthStore()
    await authStore.init()
  },
})
