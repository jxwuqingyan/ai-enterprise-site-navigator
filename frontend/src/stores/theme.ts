import { computed, ref } from 'vue'

import { mix, withAlpha } from '@/utils/color'

export type ThemeMode = 'light' | 'dark'

const THEME_KEY = 'app:theme'
const DEFAULT_PRIMARY = '#2563EB'

function readStoredTheme(): ThemeMode {
  const stored = localStorage.getItem(THEME_KEY)
  if (stored === 'dark' || stored === 'light') return stored
  return 'light'
}

export const themeMode = ref<ThemeMode>(readStoredTheme())
export const isDark = computed(() => themeMode.value === 'dark')

/** 应用明暗主题：同时维护 data-theme 与 Element Plus 依赖的 .dark 类 */
export function applyTheme(mode: ThemeMode) {
  const root = document.documentElement
  themeMode.value = mode
  root.dataset.theme = mode
  root.classList.toggle('dark', mode === 'dark')
  localStorage.setItem(THEME_KEY, mode)

  const meta = document.querySelector('meta[name="theme-color"]')
  if (meta) {
    meta.setAttribute('content', mode === 'dark' ? '#0d1117' : '#ffffff')
  }
}

export function toggleTheme() {
  applyTheme(themeMode.value === 'dark' ? 'light' : 'dark')
}

/**
 * 应用品牌主色，同时生成 Element Plus 需要的色阶。
 * 深色主题下色阶需向深色背景混合，否则浅色变体会显得刺眼。
 */
export function applyPrimaryColor(hex?: string) {
  const primary = hex && /^#?[0-9a-fA-F]{6}$/.test(hex) ? (hex.startsWith('#') ? hex : `#${hex}`) : DEFAULT_PRIMARY
  const root = document.documentElement
  const dark = themeMode.value === 'dark'
  const blendBase = dark ? '#0d1117' : '#ffffff'

  // 深色背景上直接使用原始主色会发闷，需向白色混合提亮后再作为前景色
  const effective = dark ? mix(primary, '#ffffff', 0.24) : primary

  root.style.setProperty('--app-primary', effective)
  root.style.setProperty('--app-primary-soft', withAlpha(effective, dark ? 0.18 : 0.08))

  root.style.setProperty('--el-color-primary', effective)
  root.style.setProperty('--el-color-primary-dark-2', mix(effective, '#000000', 0.2))
  ;[3, 5, 7, 8, 9].forEach((level) => {
    root.style.setProperty(
      `--el-color-primary-light-${level}`,
      mix(effective, blendBase, level / 10),
    )
  })
}

/** 初始化：主题 + 主色，二者需按固定顺序应用 */
export function initTheme(primaryColor?: string) {
  applyTheme(themeMode.value)
  applyPrimaryColor(primaryColor)
}

/** 主题切换后重算主色色阶 */
export function refreshThemeColors(primaryColor?: string) {
  applyPrimaryColor(primaryColor)
}
