<template>
  <div class="h-svh flex flex-col bg-default overflow-hidden">
    <header
      class="shrink-0 z-30 border-b border-default bg-default/80 backdrop-blur-xl supports-backdrop-filter:bg-default/60"
    >
      <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div class="flex h-14 sm:h-16 items-center justify-between">
          <NuxtLink to="/" class="text-lg sm:text-xl font-bold text-highlighted tracking-tight">
            VK Quiz
          </NuxtLink>

          <div class="flex items-center gap-2 sm:gap-3">
            <UButton
              :icon="colorMode.value === 'dark' ? 'i-lucide-sun' : 'i-lucide-moon'"
              variant="ghost"
              color="neutral"
              size="sm"
              :square="true"
              @click="toggleColorMode"
            />
            <template v-if="authStore.isAuthenticated && !authStore.isGuest">
              <NuxtLink to="/dashboard" class="hidden sm:block">
                <UButton variant="ghost" size="sm">Панель</UButton>
              </NuxtLink>
              <UButton variant="soft" size="sm" @click="authStore.logout()">Выйти</UButton>
            </template>
            <template v-else-if="authStore.isGuest">
              <NuxtLink to="/login" class="hidden sm:block">
                <UButton variant="ghost" size="sm">Войти через VK</UButton>
              </NuxtLink>
              <UButton variant="soft" size="sm" @click="authStore.logout()">Выйти</UButton>
            </template>
            <template v-else>
              <NuxtLink to="/login">
                <UButton size="sm">Войти</UButton>
              </NuxtLink>
            </template>
          </div>
        </div>
      </div>
    </header>

    <main class="flex-1 flex flex-col overflow-y-auto pb-14 sm:pb-16">
      <slot />
    </main>
  </div>
</template>

<script setup lang="ts">
const authStore = useAuthStore()
const { colorMode, toggleColorMode } = useToggleColorMode()
</script>
