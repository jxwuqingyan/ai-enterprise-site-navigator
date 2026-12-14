<script setup lang="ts">
import { Moon, Search, Setting, Sunny } from '@element-plus/icons-vue'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import BrandMark from '@/components/BrandMark.vue'
import { siteSetting } from '@/stores/site-config'
import { isDark, refreshThemeColors, toggleTheme } from '@/stores/theme'

interface Props {
  keyword?: string
  /** 是否在顶栏内展示搜索框（仅前台首页启用） */
  searchable?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  keyword: '',
  searchable: false,
})
const emit = defineEmits<{ (e: 'update:keyword', value: string): void }>()

const keywordModel = computed({
  get: () => props.keyword,
  set: (value: string) => emit('update:keyword', value),
})

const searchInputRef = ref<{ focus: () => void } | null>(null)
const now = ref(new Date())
let timer: number | undefined

onMounted(() => {
  // 顶栏显示到秒，每秒刷新一次；仅更新一个 ref，开销可忽略
  timer = window.setInterval(() => {
    now.value = new Date()
  }, 1000)
  window.addEventListener('keydown', handleShortcut)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
  window.removeEventListener('keydown', handleShortcut)
})

/**
 * 聚焦搜索：
 * - "/" 是主入口，浏览器未占用，Mac 与 Windows 表现一致
 * - Ctrl/⌘ + K 作为补充，但 Chrome 会优先用它聚焦地址栏，网页无法可靠拦截
 */
function handleShortcut(event: KeyboardEvent) {
  if (!props.searchable) return

  const target = event.target as HTMLElement | null
  const tag = target?.tagName
  const editing =
    tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || Boolean(target?.isContentEditable)

  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    searchInputRef.value?.focus()
    return
  }

  // 输入态下不拦截 "/"，否则无法正常输入斜杠
  if (event.key === '/' && !editing) {
    event.preventDefault()
    searchInputRef.value?.focus()
  }
}

const WEEKDAYS = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六']

const dateText = computed(() => {
  const d = now.value
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`
})

const weekdayText = computed(() => WEEKDAYS[now.value.getDay()])

const timeText = computed(() => {
  const d = now.value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
})

function handleToggleTheme() {
  toggleTheme()
  // 深色下主色阶需重新按深色背景混合
  refreshThemeColors(siteSetting.value.primary_color)
}
</script>

<template>
  <header class="site-header">
    <div class="app-container header-inner">
      <router-link to="/" class="brand" aria-label="返回导航首页">
        <BrandMark :name="siteSetting.site_name" :logo-url="siteSetting.logo_url" :size="34" />
        <span class="brand__text">
          <span class="brand__name">{{ siteSetting.site_name }}</span>
          <span v-if="siteSetting.site_subtitle" class="brand__subtitle">
            {{ siteSetting.site_subtitle }}
          </span>
        </span>
      </router-link>

      <div v-if="searchable" class="header-search">
        <el-input
          ref="searchInputRef"
          v-model="keywordModel"
          placeholder="搜索站点名称、描述或网址"
          clearable
          :prefix-icon="Search"
        >
          <template #suffix>
            <kbd v-if="!keywordModel" class="header-search__kbd" title="按 / 聚焦搜索">
              /
            </kbd>
          </template>
        </el-input>
      </div>

      <div class="header-actions">
        <div v-if="siteSetting.show_clock" class="clock">
          <span class="clock__date">{{ dateText }}</span>
          <span class="clock__weekday">{{ weekdayText }}</span>
          <span class="clock__time">{{ timeText }}</span>
        </div>

        <button
          class="icon-button"
          type="button"
          :title="isDark ? '切换到浅色模式' : '切换到深色模式'"
          :aria-label="isDark ? '切换到浅色模式' : '切换到深色模式'"
          @click="handleToggleTheme"
        >
          <el-icon :size="16">
            <Sunny v-if="isDark" />
            <Moon v-else />
          </el-icon>
        </button>

        <a class="icon-button" href="/admin" title="管理后台" aria-label="管理后台">
          <el-icon :size="16"><Setting /></el-icon>
        </a>
      </div>
    </div>
  </header>
</template>

<style scoped lang="scss">
.site-header {
  position: sticky;
  top: 0;
  z-index: 20;
  /* 使用不透明底色：毛玻璃在部分渲染环境下会接近透明，
     滚动时顶栏与内容混在一起，反而失去固定导航的作用 */
  background: var(--app-surface);
  border-bottom: 1px solid var(--app-border);
}

.header-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: var(--app-header-height);
  gap: var(--app-space-4);
}

.brand {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  min-width: 0;
  flex-shrink: 0;
  max-width: 240px;
}

.brand__text {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.2;
}

.brand__name {
  font-size: var(--app-fs-md);
  font-weight: 600;
  letter-spacing: -0.01em;
  color: var(--app-text-1);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.brand__subtitle {
  margin-top: 2px;
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.header-search {
  flex: 1;
  max-width: 480px;
  margin: 0 var(--app-space-4);

  :deep(.el-input__wrapper) {
    box-shadow: 0 0 0 1px var(--app-border) inset;
    background: var(--app-bg-subtle);
    border-radius: var(--app-radius-sm);

    &:hover {
      box-shadow: 0 0 0 1px var(--app-border-strong) inset;
    }
  }

  :deep(.el-input__wrapper.is-focus) {
    background: var(--app-surface);
    box-shadow: 0 0 0 1px var(--app-primary) inset;
  }
}

.header-search__kbd {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 4px;
  font-family: var(--app-font-mono);
  font-size: 11px;
  line-height: 1;
  color: var(--app-text-3);
  background: var(--app-bg);
  border: 1px solid var(--app-border);
  border-bottom-width: 2px;
  border-radius: 4px;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: var(--app-space-2);
  flex-shrink: 0;
}

.clock {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin-right: var(--app-space-2);
  padding-right: var(--app-space-4);
  border-right: 1px solid var(--app-divider);
  font-size: var(--app-fs-sm);
  color: var(--app-text-2);
  font-variant-numeric: tabular-nums;
}

.clock__weekday {
  color: var(--app-text-3);
}

.clock__time {
  color: var(--app-text-3);
  font-family: var(--app-font-mono);
  font-size: var(--app-fs-xs);
}

.icon-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  color: var(--app-text-2);
  background: transparent;
  border: 1px solid transparent;
  border-radius: var(--app-radius-sm);
  cursor: pointer;
  transition: background-color 0.16s ease, color 0.16s ease, border-color 0.16s ease;

  &:hover {
    color: var(--app-text-1);
    background: var(--app-bg-subtle);
    border-color: var(--app-border);
  }
}

@media (max-width: 768px) {
  .site-header {
    padding-bottom: var(--app-space-2);
  }

  /* 窄屏把搜索框单独放到第二行，避免与品牌、操作区争抢宽度 */
  .header-inner {
    height: auto;
    flex-wrap: wrap;
    gap: var(--app-space-2);
    padding-top: var(--app-space-2);
  }

  .brand {
    order: 1;
    max-width: none;
    flex: 1;
  }

  .header-actions {
    order: 2;
  }

  .header-search {
    order: 3;
    flex: 1 0 100%;
    max-width: none;
    margin: 0;
    padding-top: var(--app-space-2);
  }

  .header-search__kbd {
    display: none;
  }

  .brand__subtitle {
    display: none;
  }

  .clock {
    display: none;
  }
}

</style>
