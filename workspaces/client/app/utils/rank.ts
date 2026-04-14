export function rankEmoji(rank: number): string {
  return rank === 1 ? '🥇' : rank === 2 ? '🥈' : '🥉'
}

export function rankBadgeClass(rank: number): string {
  if (rank === 1) return 'bg-yellow-400/20 text-yellow-600 dark:text-yellow-400'
  if (rank === 2) return 'bg-gray-300/20 text-gray-600 dark:text-gray-300'
  if (rank === 3) return 'bg-orange-400/20 text-orange-600 dark:text-orange-400'
  return 'bg-elevated text-muted'
}

export function leaderboardRowClass(rank: number): string {
  if (rank === 1) return 'border-yellow-400/40 bg-yellow-400/5'
  if (rank === 2) return 'border-gray-300/40 bg-gray-300/5'
  if (rank === 3) return 'border-orange-400/40 bg-orange-400/5'
  return 'border-default bg-elevated'
}
