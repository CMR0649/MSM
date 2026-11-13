export type ThemeMode = 'system' | 'light' | 'dark'
export type Accent = 'green' | 'blue' | 'purple' | 'orange' | 'teal'

export const accents: { id: Accent; label: string; color: string }[] = [
  { id: 'green', label: 'Minecraft 绿', color: '#3c8527' },
  { id: 'blue', label: 'Win10 蓝', color: '#0078d4' },
  { id: 'purple', label: '紫', color: '#8764b8' },
  { id: 'orange', label: '橙', color: '#ca5010' },
  { id: 'teal', label: '青', color: '#038387' },
]

class ThemeStore {
  mode = $state<ThemeMode>('system')
  accent = $state<Accent>('green')
  resolved = $state<'light' | 'dark'>('light')

  private media: MediaQueryList | null = null

  init() {
    try {
      const mode = localStorage.getItem('msm-theme') as ThemeMode | null
      if (mode === 'system' || mode === 'light' || mode === 'dark') this.mode = mode
      const accent = localStorage.getItem('msm-accent') as Accent | null
      if (accent && accents.some((a) => a.id === accent)) this.accent = accent
    } catch {
      /* ignore */
    }
    this.media = window.matchMedia('(prefers-color-scheme: dark)')
    this.media.addEventListener('change', this.onSystemChange)
    this.apply()
  }

  private onSystemChange = () => {
    if (this.mode === 'system') this.apply()
  }

  setMode(mode: ThemeMode) {
    this.mode = mode
    localStorage.setItem('msm-theme', mode)
    this.apply()
  }

  setAccent(accent: Accent) {
    this.accent = accent
    localStorage.setItem('msm-accent', accent)
    this.apply()
  }

  apply() {
    this.resolved =
      this.mode === 'dark' ||
      (this.mode === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)
        ? 'dark'
        : 'light'
    document.documentElement.dataset.theme = this.resolved
    document.documentElement.dataset.accent = this.accent
  }
}

export const theme = new ThemeStore()
