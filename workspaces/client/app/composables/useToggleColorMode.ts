const THEME_TRANSITION_CLASS = 'theme-transition'
const THEME_TRANSITION_MS = 200

export function useToggleColorMode() {
  const colorMode = useColorMode()

  function toggleColorMode() {
    if (!import.meta.client) return
    const html = document.documentElement
    html.classList.add(THEME_TRANSITION_CLASS)
    colorMode.preference = colorMode.value === 'dark' ? 'light' : 'dark'
    window.setTimeout(() => html.classList.remove(THEME_TRANSITION_CLASS), THEME_TRANSITION_MS)
  }

  return { colorMode, toggleColorMode }
}
