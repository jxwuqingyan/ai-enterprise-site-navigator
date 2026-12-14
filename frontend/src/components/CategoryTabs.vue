<script setup lang="ts">
import type { Category } from '@/api/types'

interface Props {
  categories: Category[]
  activeId: number | 'all'
  totalCount: number
}

defineProps<Props>()

const emit = defineEmits<{ (e: 'update:activeId', value: number | 'all'): void }>()
</script>

<template>
  <div class="tabs-bar">
    <div class="app-container tabs-scroll">
      <button
        type="button"
        class="tab"
        :class="{ 'is-active': activeId === 'all' }"
        @click="emit('update:activeId', 'all')"
      >
        全部
        <span class="tab__count">{{ totalCount }}</span>
      </button>

      <button
        v-for="category in categories"
        :key="category.id"
        type="button"
        class="tab"
        :class="{ 'is-active': activeId === category.id }"
        @click="emit('update:activeId', category.id)"
      >
        <span class="tab__dot" :style="{ background: category.color }" />
        {{ category.name }}
        <span class="tab__count">{{ category.sites?.length ?? 0 }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped lang="scss">
.tabs-bar {
  position: sticky;
  top: var(--app-header-height);
  z-index: 15;
  background: var(--app-bg);
  border-bottom: 1px solid var(--app-border);
}

.tabs-scroll {
  display: flex;
  align-items: center;
  gap: 2px;
  overflow-x: auto;
  scrollbar-width: none;
  padding-top: 10px;
  padding-bottom: 10px;

  &::-webkit-scrollbar {
    display: none;
  }
}

.tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
  height: 30px;
  padding: 0 12px;
  font-size: var(--app-fs-sm);
  font-weight: 500;
  color: var(--app-text-2);
  background: transparent;
  border: 1px solid transparent;
  border-radius: var(--app-radius-sm);
  cursor: pointer;
  transition: background-color 0.16s ease, color 0.16s ease, border-color 0.16s ease;
  white-space: nowrap;

  &:hover {
    color: var(--app-text-1);
    background: var(--app-bg-subtle);
  }

  &.is-active {
    color: var(--app-primary);
    background: var(--app-primary-soft);
    border-color: color-mix(in srgb, var(--app-primary) 22%, transparent);
  }
}

.tab__dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}

.tab__count {
  font-size: 11px;
  font-weight: 500;
  color: var(--app-text-3);
  font-variant-numeric: tabular-nums;
}

.tab.is-active .tab__count {
  color: color-mix(in srgb, var(--app-primary) 70%, var(--app-text-3));
}

@media (max-width: 768px) {
  .tabs-bar {
    /* 移动端顶栏为两行（品牌 + 搜索），高度约 99px；
       预留 1px 重叠，避免滚动时出现缝隙 */
    top: 98px;
  }

  .tabs-scroll {
    padding-top: 8px;
    padding-bottom: 8px;
  }
}
</style>
