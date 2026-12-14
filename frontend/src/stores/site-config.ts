import { ref } from 'vue'

import { fetchSiteSetting } from '@/api'
import type { SystemSetting } from '@/api/types'
import { applyPrimaryColor } from '@/stores/theme'

const FALLBACK_SETTING: SystemSetting = {
  id: 1,
  site_name: '企业站点导航',
  site_subtitle: '快速访问企业内部资源',
  logo_url: '',
  favicon_url: '',
  primary_color: '#2563EB',
  footer_text: '',
  icp_number: '',
  police_number: '',
  show_clock: true,
  updated_at: '',
}

export const siteSetting = ref<SystemSetting>({ ...FALLBACK_SETTING })
export const settingLoaded = ref(false)

/** 同步浏览器标签页标题与图标 */
function syncDocumentBranding(setting: SystemSetting) {
  document.title = setting.site_name || FALLBACK_SETTING.site_name

  const iconHref = setting.favicon_url || setting.logo_url
  if (iconHref) {
    let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    if (!link) {
      link = document.createElement('link')
      link.rel = 'icon'
      document.head.appendChild(link)
    }
    // 加时间戳避免替换 logo 后浏览器仍用旧图标
    link.type = iconHref.endsWith('.svg') ? 'image/svg+xml' : 'image/png'
    link.href = `${iconHref}${iconHref.includes('?') ? '&' : '?'}v=${Date.now()}`
  }
}

/**
 * 读取站点配置。失败时静默降级到默认值，
 * 保证内网环境下即使接口异常也仍能展示导航内容。
 */
export async function loadSiteSetting(force = false): Promise<SystemSetting> {
  if (settingLoaded.value && !force) return siteSetting.value

  try {
    const setting = await fetchSiteSetting()
    siteSetting.value = { ...FALLBACK_SETTING, ...setting }
  } catch {
    siteSetting.value = { ...FALLBACK_SETTING }
  } finally {
    settingLoaded.value = true
    applyPrimaryColor(siteSetting.value.primary_color)
    syncDocumentBranding(siteSetting.value)
  }

  return siteSetting.value
}

/** 后台保存配置后调用，使前台立即反映新品牌 */
export function applySettingLocally(setting: SystemSetting) {
  siteSetting.value = { ...FALLBACK_SETTING, ...setting }
  settingLoaded.value = true
  applyPrimaryColor(siteSetting.value.primary_color)
  syncDocumentBranding(siteSetting.value)
}
