<template>
  <div class="space-y-1.5">
    <div
      v-for="entry in entries"
      :key="entry.user_id"
      class="flex items-center gap-2.5 sm:gap-3 px-3 sm:px-4 py-2.5 sm:py-3 rounded-xl border transition-colors"
      :class="leaderboardRowClass(entry.rank)"
    >
      <div
        class="shrink-0 size-8 rounded-full flex items-center justify-center font-bold text-xs"
        :class="rankBadgeClass(entry.rank)"
      >
        {{ entry.rank <= 3 ? rankEmoji(entry.rank) : `#${entry.rank}` }}
      </div>

      <img
        :src="avatarUrl(entry.avatar_url, entry.user_id)"
        :alt="entry.display_name"
        class="size-8 rounded-full object-cover shrink-0"
      />
      <div class="flex-1 min-w-0">
        <span class="text-sm font-medium text-highlighted truncate block">
          {{ entry.display_name }}
          <span v-if="entry.user_id === currentUserId" class="text-xs text-muted">(вы)</span>
        </span>
        <span v-if="'correct_answers' in entry" class="text-xs text-muted">
          {{ (entry as SessionResult).correct_answers }}
          {{ ruCorrectAnswers((entry as SessionResult).correct_answers) }}
        </span>
      </div>

      <span class="font-bold text-base sm:text-lg text-highlighted tabular-nums shrink-0">
        {{ entry.score }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { LeaderboardEntry, SessionResult } from '~/types'
import { rankEmoji, rankBadgeClass, leaderboardRowClass } from '~/utils/rank'
import { avatarUrl } from '~/utils/avatar'

defineProps<{
  entries: readonly (LeaderboardEntry | SessionResult)[]
  currentUserId?: string
}>()
</script>
