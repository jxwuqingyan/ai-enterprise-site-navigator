<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { isDark } from '@/stores/theme'
import { hashHue, hueToColors } from '@/utils/color'

interface Props {
  url: string
  name: string
  /** 后台手动指定的图标，优先级最高 */
  iconUrl?: string
  size?: number
}

const props = withDefaults(defineProps<Props>(), {
  iconUrl: '',
  size: 34,
})

/** 记录自定义图标与 favicon 的加载结果，任一失败则继续降级 */
const iconFailed = ref(false)
const faviconFailed = ref(false)

watch(
  () => [props.iconUrl, props.url],
  () => {
    iconFailed.value = false
    faviconFailed.value = false
  },
)

const faviconSrc = computed(() => {
  try {
    return `${new URL(props.url).origin}/favicon.ico`
  } catch {
    return ''
  }
})

/** 展示优先级：自定义图标 → 站点 favicon → 字母标识 */
const activeSrc = computed(() => {
  if (props.iconUrl && !iconFailed.value) return props.iconUrl
  if (faviconSrc.value && !faviconFailed.value) return faviconSrc.value
  return ''
})

function handleError() {
  // 自定义图标失败时退到 favicon，favicon 失败再退到字母
  if (props.iconUrl && !iconFailed.value) {
    iconFailed.value = true
    return
  }
  faviconFailed.value = true
}

const initial = computed(() => {
  const trimmed = (props.name || '').trim()
  return trimmed ? trimmed.slice(0, 1).toUpperCase() : '·'
})

/** 字母标识的颜色由站点地址哈希生成，同分类内也能区分 */
const letterColors = computed(() => hueToColors(hashHue(props.url || props.name), isDark.value))

const boxStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  borderRadius: '9px',
}))
</script>

<template>
  <span class="site-favicon" :style="boxStyle">
    <img
      v-if="activeSrc"
      :src="activeSrc"
      alt=""
      loading="lazy"
      referrerpolicy="no-referrer"
      @error="handleError"
    />
    <span
      v-else
      class="site-favicon__fallback"
      :style="{ background: letterColors.bg, color: letterColors.fg }"
    >
      {{ initial }}
    </span>
  </span>
</template>

<style scoped lang="scss">
.site-favicon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--app-bg-subtle);
  border: 1px solid var(--app-border);

  img {
    width: 68%;
    height: 68%;
    object-fit: contain;
  }
}

/* 深色卡片上使用浅底，否则黑色系 logo 会与背景糊在一起 */
html[data-theme='dark'] .site-favicon {
  background: #f3f5f8;
  border-color: transparent;
}

.site-favicon__fallback {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  line-height: 1;
  font-size: 15px;
}
</style>
