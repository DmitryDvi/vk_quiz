export function avatarUrl(avatarUrlValue: string | null | undefined, userId: string): string {
  return avatarUrlValue || `https://api.dicebear.com/7.x/thumbs/svg?seed=${userId}`
}
