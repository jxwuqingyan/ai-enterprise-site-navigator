<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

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
/** 已成功加载的地址；只有它出现后图片才淡入，等待期间始终显示字母标识 */
const loadedSrc = ref('')
let probeTimer: ReturnType<typeof setTimeout> | undefined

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

function clearProbeTimer() {
  if (probeTimer !== undefined) {
    clearTimeout(probeTimer)
    probeTimer = undefined
  }
}

function handleLoad() {
  loadedSrc.value = activeSrc.value
  clearProbeTimer()
}

function handleError() {
  // 自定义图标失败时退到 favicon，favicon 失败再退到字母
  if (props.iconUrl && !iconFailed.value) {
    iconFailed.value = true
    return
  }
  faviconFailed.value = true
}

watch(
  activeSrc,
  (src) => {
    loadedSrc.value = ''
    clearProbeTimer()
    // 跨站 favicon 常不可达（DNS / 连接挂起），浏览器可能迟迟不触发 error。
    // 3s 内没加载成功就降级到字母并摘掉 img，避免请求一直挂着、图标框一直空白。
    if (src && src === faviconSrc.value) {
      probeTimer = setTimeout(() => {
        if (loadedSrc.value !== src) faviconFailed.value = true
      }, 3000)
    }
  },
  { immediate: true },
)

onBeforeUnmount(clearProbeTimer)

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
      class="site-favicon__img"
      :class="{ 'is-loaded': loadedSrc === activeSrc }"
      :src="activeSrc"
      alt=""
      loading="lazy"
      referrerpolicy="no-referrer"
      @load="handleLoad"
      @error="handleError"
    />
    <span
      class="site-favicon__fallback"
      :class="{ 'is-hidden': !!loadedSrc }"
      :style="{ background: letterColors.bg, color: letterColors.fg }"
    >
      {{ initial }}
    </span>
  </span>
</template>

<style scoped lang="scss">
.site-favicon {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--app-bg-subtle);
  border: 1px solid var(--app-border);
}

/* 深色卡片上使用浅底，否则黑色系 logo 会与背景糊在一起 */
html[data-theme='dark'] .site-favicon {
  background: #f3f5f8;
  border-color: transparent;
}

/* 图片与字母标识叠在同一层：字母立即可见，图片加载成功后交叉淡入 */
.site-favicon__img {
  position: absolute;
  inset: 0;
  width: 68%;
  height: 68%;
  margin: auto;
  object-fit: contain;
  opacity: 0;
  transition: opacity 0.12s ease;

  &.is-loaded {
    opacity: 1;
  }
}

.site-favicon__fallback {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  line-height: 1;
  font-size: 15px;
  transition: opacity 0.12s ease;

  &.is-hidden {
    opacity: 0;
  }
}
</style>
