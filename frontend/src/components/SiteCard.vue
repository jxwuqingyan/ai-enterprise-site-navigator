<script setup lang="ts">
import { computed } from 'vue'

import type { Site } from '@/api/types'
import SiteFavicon from '@/components/SiteFavicon.vue'

interface Props {
  site: Site
  keyword?: string
}

const props = withDefaults(defineProps<Props>(), {
  keyword: '',
})

interface Segment {
  text: string
  hit: boolean
}

/** 将文本按关键词切成片段，命中部分单独渲染，避免使用 v-html */
function splitHighlight(text: string, keyword: string): Segment[] {
  const source = text || ''
  const needle = keyword.trim()
  if (!needle) return [{ text: source, hit: false }]

  const lowerSource = source.toLowerCase()
  const lowerNeedle = needle.toLowerCase()
  const segments: Segment[] = []
  let cursor = 0

  while (cursor < source.length) {
    const index = lowerSource.indexOf(lowerNeedle, cursor)
    if (index === -1) {
      segments.push({ text: source.slice(cursor), hit: false })
      break
    }
    if (index > cursor) {
      segments.push({ text: source.slice(cursor, index), hit: false })
    }
    segments.push({ text: source.slice(index, index + needle.length), hit: true })
    cursor = index + needle.length
  }

  return segments.length ? segments : [{ text: source, hit: false }]
}

const nameSegments = computed(() => splitHighlight(props.site.name, props.keyword))
const descSegments = computed(() => splitHighlight(props.site.description || '', props.keyword))

const host = computed(() => {
  try {
    return new URL(props.site.url).hostname.replace(/^www\./, '')
  } catch {
    return props.site.url
  }
})
</script>

<template>
  <a
    class="site-card"
    :href="site.url"
    target="_blank"
    rel="noopener noreferrer"
    :title="site.description || site.name"
  >
    <SiteFavicon :url="site.url" :name="site.name" :icon-url="site.icon_url" :size="34" />

    <div class="site-card__body">
      <div class="site-card__title">
        <span class="site-card__name">
          <template v-for="(segment, index) in nameSegments" :key="`n-${index}`">
            <mark v-if="segment.hit">{{ segment.text }}</mark>
            <template v-else>{{ segment.text }}</template>
          </template>
        </span>
      </div>

      <!-- 有描述时展示描述，无描述时用域名兜底，避免卡片右半边空洞 -->
      <p v-if="site.description" class="site-card__desc">
        <template v-for="(segment, index) in descSegments" :key="`d-${index}`">
          <mark v-if="segment.hit">{{ segment.text }}</mark>
          <template v-else>{{ segment.text }}</template>
        </template>
      </p>
      <p v-else class="site-card__desc site-card__desc--host">{{ host }}</p>
    </div>

    <svg class="site-card__arrow" viewBox="0 0 16 16" aria-hidden="true">
      <path
        d="M6 3.5 10.5 8 6 12.5"
        fill="none"
        stroke="currentColor"
        stroke-width="1.6"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </a>
</template>

<style scoped lang="scss">
.site-card {
  position: relative;
  display: flex;
  gap: var(--app-space-3);
  align-items: center;
  padding: 13px var(--app-space-4);
  min-height: 74px;
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
  transition: border-color 0.16s ease, box-shadow 0.16s ease, transform 0.16s ease,
    background-color 0.16s ease;

  &:hover {
    border-color: color-mix(in srgb, var(--app-primary) 36%, var(--app-border));
    background: var(--app-surface-hover);
    box-shadow: var(--app-shadow-sm);
    transform: translateY(-1px);

    .site-card__arrow {
      opacity: 1;
      transform: translateX(1px);
      color: var(--app-primary);
    }
  }

  &:active {
    transform: translateY(0);
  }
}

.site-card__body {
  min-width: 0;
  flex: 1;
  padding-right: 16px;
}

.site-card__title {
  display: flex;
  align-items: baseline;
  min-width: 0;
}

.site-card__name {
  min-width: 0;
  flex: 1;
  font-size: var(--app-fs-base);
  font-weight: 600;
  color: var(--app-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.site-card__desc--host {
  font-family: var(--app-font-mono);
  font-size: 11px;
  letter-spacing: -0.01em;
}

.site-card__desc {
  margin-top: 3px;
  font-size: var(--app-fs-xs);
  line-height: 1.55;
  color: var(--app-text-3);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

mark {
  padding: 0 1px;
  background: color-mix(in srgb, var(--app-primary) 13%, transparent);
  color: inherit;
  font-weight: 600;
  border-radius: 2px;
}

.site-card__arrow {
  position: absolute;
  right: 12px;
  top: 50%;
  width: 14px;
  height: 14px;
  margin-top: -7px;
  color: var(--app-text-3);
  opacity: 0.45;
  transition: opacity 0.16s ease, transform 0.16s ease, color 0.16s ease;
}
</style>
