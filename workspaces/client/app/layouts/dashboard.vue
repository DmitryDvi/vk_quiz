<template>
  <div class="min-h-screen bg-default">
    <aside
      class="hidden lg:fixed lg:inset-y-0 lg:z-40 lg:flex lg:w-72 lg:flex-col border-r border-default bg-default"
    >
      <div class="flex h-16 items-center px-6">
        <NuxtLink to="/" class="text-xl font-bold text-highlighted tracking-tight">
          VK Quiz
        </NuxtLink>
      </div>

      <nav class="flex-1 px-3 py-2 space-y-0.5 overflow-y-auto">
        <NuxtLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors duration-150"
          :class="
            isActive(item.to)
              ? 'bg-primary/10 text-primary'
              : 'text-muted hover:text-highlighted hover:bg-elevated'
          "
        >
          <UIcon :name="item.icon" class="size-5 shrink-0" />
          {{ item.label }}
        </NuxtLink>
      </nav>

      <div class="p-3 border-t border-default space-y-1">
        <NuxtLink to="/" class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted hover:text-highlighted hover:bg-elevated transition-colors duration-150">
          <UIcon name="i-lucide-home" class="size-5 shrink-0" />
          На главную
        </NuxtLink>
        <button
          class="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted hover:text-highlighted hover:bg-elevated transition-colors duration-150"
          @click="toggleColorMode"
        >
          <UIcon :name="colorMode.value === 'dark' ? 'i-lucide-sun' : 'i-lucide-moon'" class="size-5 shrink-0" />
          {{ colorMode.value === 'dark' ? 'Светлая тема' : 'Тёмная тема' }}
        </button>
      </div>
    </aside>

    <header
      class="lg:hidden sticky top-0 z-30 flex h-14 items-center justify-between border-b border-default bg-default/80 backdrop-blur-xl px-4"
    >
      <NuxtLink to="/" class="text-lg font-bold text-highlighted tracking-tight">
        VK Quiz
      </NuxtLink>
      <div class="flex items-center gap-2">
        <UButton
          :icon="colorMode.value === 'dark' ? 'i-lucide-sun' : 'i-lucide-moon'"
          variant="ghost"
          color="neutral"
          size="xs"
          :square="true"
          @click="toggleColorMode"
        />
      </div>
    </header>

    <div class="lg:pl-72">
      <main class="min-h-screen px-4 py-6 pb-24 sm:px-6 lg:px-8 lg:py-8 lg:pb-8">
        <slot />
      </main>
    </div>

    <nav
      class="lg:hidden fixed bottom-0 inset-x-0 z-30 border-t border-default bg-default/80 supports-backdrop-filter:bg-transparent supports-backdrop-filter:backdrop-blur-xl pb-safe"
    >
      <div class="flex items-stretch justify-around h-16">
        <NuxtLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="flex flex-1 flex-col items-center justify-center gap-1 text-xs font-medium transition-colors duration-150"
          :class="isActive(item.to) ? 'text-primary' : 'text-muted'"
        >
          <UIcon :name="item.icon" class="size-5" />
          <span>{{ item.label }}</span>
        </NuxtLink>
      </div>
    </nav>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const { colorMode, toggleColorMode } = useToggleColorMode()

const navItems = [
  { to: '/dashboard', icon: 'i-lucide-layout-dashboard', label: 'Обзор' },
  { to: '/dashboard/quizzes', icon: 'i-lucide-list', label: 'Мои квизы' },
  { to: '/dashboard/lobbies', icon: 'i-lucide-radio', label: 'Лобби' },
  { to: '/dashboard/history', icon: 'i-lucide-history', label: 'История' },
]

function isActive(path: string) {
  if (path === '/dashboard') return route.path === '/dashboard'
  return route.path.startsWith(path)
}
</script>
