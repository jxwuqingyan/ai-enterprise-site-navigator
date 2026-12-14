/**
 * 颜色工具：用于根据后台配置的主色生成 Element Plus 所需的色阶
 */

export interface RGB {
  r: number
  g: number
  b: number
}

export function hexToRgb(hex: string): RGB | null {
  const normalized = hex.trim().replace('#', '')
  const full =
    normalized.length === 3
      ? normalized
          .split('')
          .map((c) => c + c)
          .join('')
      : normalized

  if (!/^[0-9a-fA-F]{6}$/.test(full)) return null

  return {
    r: parseInt(full.slice(0, 2), 16),
    g: parseInt(full.slice(2, 4), 16),
    b: parseInt(full.slice(4, 6), 16),
  }
}

export function rgbToHex({ r, g, b }: RGB): string {
  const toHex = (v: number) =>
    Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, '0')
  return `#${toHex(r)}${toHex(g)}${toHex(b)}`
}

/** 将 color 与 target 按 weight 比例混合（weight 为目标色的占比 0~1） */
export function mix(color: string, target: string, weight: number): string {
  const a = hexToRgb(color)
  const b = hexToRgb(target)
  if (!a || !b) return color

  return rgbToHex({
    r: a.r * (1 - weight) + b.r * weight,
    g: a.g * (1 - weight) + b.g * weight,
    b: a.b * (1 - weight) + b.b * weight,
  })
}

export function withAlpha(hex: string, alpha: number): string {
  const rgb = hexToRgb(hex)
  if (!rgb) return hex
  return `rgba(${rgb.r}, ${rgb.g}, ${rgb.b}, ${alpha})`
}

/** 依据背景明暗判断应使用的文字颜色 */
export function readableTextColor(bg: string): string {
  const rgb = hexToRgb(bg)
  if (!rgb) return '#ffffff'
  // 相对亮度近似算法
  const luminance = (0.299 * rgb.r + 0.587 * rgb.g + 0.114 * rgb.b) / 255
  return luminance > 0.62 ? '#12161f' : '#ffffff'
}

/**
 * 依据字符串生成稳定的色相，用于没有 favicon 的站点标识。
 * 同一站点每次渲染颜色一致；不同站点即使同分类也能区分开。
 */
export function hashHue(seed: string): number {
  let hash = 0
  for (let index = 0; index < seed.length; index += 1) {
    hash = (hash * 31 + seed.charCodeAt(index)) % 360
  }
  // 避开纯黄与纯绿区间，保证白色文字始终可读
  return (hash + 200) % 360
}

export function hueToColors(hue: number, dark: boolean) {
  return {
    // 深色主题下提高亮度，避免标识块发闷
    fg: `hsl(${hue}, ${dark ? 64 : 56}%, ${dark ? 70 : 44}%)`,
    bg: `hsla(${hue}, ${dark ? 64 : 56}%, ${dark ? 70 : 44}%, ${dark ? 0.16 : 0.12})`,
  }
}
