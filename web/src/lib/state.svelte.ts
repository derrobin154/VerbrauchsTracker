import type { Status, User } from './api'

export const app = $state<{ user: User | null; status: Status | null }>({ user: null, status: null })

function currentPath() {
  return location.hash.replace(/^#/, '') || '/'
}

export const route = $state({ path: currentPath() })

addEventListener('hashchange', () => {
  route.path = currentPath()
  scrollTo(0, 0)
})

export function go(path: string) {
  location.hash = path
}

export type Theme = 'light' | 'dark' | 'system'

declare global {
  interface Window {
    /** Defined in public/theme.js. */
    applyTheme(theme: Theme): void
  }
}

const stored = localStorage.getItem('theme')

export const theme = $state<{ choice: Theme }>({
  choice: stored === 'light' || stored === 'dark' ? stored : 'system',
})

export function setTheme(choice: Theme) {
  theme.choice = choice
  if (choice === 'system') localStorage.removeItem('theme')
  else localStorage.setItem('theme', choice)
  window.applyTheme(choice)
}

export function toggleTheme() {
  setTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark')
}
