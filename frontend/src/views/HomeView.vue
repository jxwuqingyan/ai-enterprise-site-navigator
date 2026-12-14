<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { fetchCategoriesWithSites } from '@/api'
import type { Category, Site } from '@/api/types'
import AppHeader from '@/components/AppHeader.vue'
import CategoryTabs from '@/components/CategoryTabs.vue'
import SiteCard from '@/components/SiteCard.vue'
import SiteFooter from '@/components/SiteFooter.vue'
import { loadSiteSetting } from '@/stores/site-config'

interface Group {
  category: Category
  sites: Site[]
}

const loading = ref(true)
const loadError = ref('')
const categories = ref<Category[]>([])
const keyword = ref('')
const activeId = ref<number | 'all'>('all')

const totalSites = computed(() =>
  categories.value.reduce((sum, category) => sum + (category.sites?.length ?? 0), 0),
)

const matchedKeyword = computed(() => keyword.value.trim().toLowerCase())

function matchSite(site: Site): boolean {
  const needle = matchedKeyword.value
  if (!needle) return true
  return (
    site.name.toLowerCase().includes(needle) ||
    (site.description || '').toLowerCase().includes(needle) ||
    site.url.toLowerCase().includes(needle)
  )
}

/** 依据当前选项卡与关键词生成分组，空分组不渲染 */
const groups = computed<Group[]>(() => {
  const scoped =
    activeId.value === 'all'
      ? categories.value
      : categories.value.filter((category) => category.id === activeId.value)

  return scoped
    .map((category) => ({
      category,
      sites: (category.sites ?? []).filter(matchSite),
    }))
    .filter((group) => group.sites.length > 0)
})

const visibleCount = computed(() =>
  groups.value.reduce((sum, group) => sum + group.sites.length, 0),
)

async function loadData() {
  loading.value = true
  loadError.value = ''
  try {
    const [list] = await Promise.all([fetchCategoriesWithSites(), loadSiteSetting()])
    categories.value = [...(list ?? [])].sort((a, b) => a.order - b.order)
  } catch (err) {
    loadError.value = (err as Error).message || '站点数据加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<template>
  <div class="home">
    <AppHeader v-model:keyword="keyword" searchable />

    <CategoryTabs
      v-model:active-id="activeId"
      :categories="categories"
      :total-count="totalSites"
    />

    <main class="app-container main">
      <!-- 加载骨架：保持与真实卡片相同的网格节奏，避免布局跳动 -->
      <div v-if="loading" class="site-grid">
        <div v-for="index in 8" :key="index" class="skeleton-card">
          <el-skeleton animated>
            <template #template>
              <div class="skeleton-card__inner">
                <el-skeleton-item variant="image" class="skeleton-card__icon" />
                <div class="skeleton-card__text">
                  <el-skeleton-item variant="text" style="width: 45%" />
                  <el-skeleton-item variant="text" style="width: 80%; margin-top: 8px" />
                </div>
              </div>
            </template>
          </el-skeleton>
        </div>
      </div>

      <el-result
        v-else-if="loadError"
        icon="error"
        title="数据加载失败"
        :sub-title="loadError"
      >
        <template #extra>
          <el-button type="primary" @click="loadData">重新加载</el-button>
        </template>
      </el-result>

      <el-empty
        v-else-if="!groups.length"
        :description="
          matchedKeyword
            ? `没有找到与「${keyword.trim()}」相关的站点`
            : '暂无站点数据，请前往管理后台添加'
        "
      >
        <el-button v-if="matchedKeyword" @click="keyword = ''">清除搜索</el-button>
      </el-empty>

      <template v-else>
        <div v-if="matchedKeyword" class="result-hint">
          找到 <strong>{{ visibleCount }}</strong> 个匹配「{{ keyword.trim() }}」的站点
        </div>

        <section v-for="group in groups" :key="group.category.id" class="group">
          <div class="group__head">
            <span class="group__dot" :style="{ background: group.category.color }" />
            <h2 class="group__title">{{ group.category.name }}</h2>
            <span class="group__count">{{ group.sites.length }}</span>
            <span class="group__line" />
          </div>

          <div class="site-grid">
            <SiteCard
              v-for="site in group.sites"
              :key="site.id"
              :site="site"
              :keyword="keyword.trim()"
            />
          </div>
        </section>
      </template>
    </main>

    <SiteFooter />
  </div>
</template>

<style scoped lang="scss">
.home {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
}

.main {
  flex: 1;
  padding-top: var(--app-space-5);
  padding-bottom: var(--app-space-10);
}

.result-hint {
  margin-bottom: var(--app-space-4);
  font-size: var(--app-fs-sm);
  color: var(--app-text-3);

  strong {
    color: var(--app-primary);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
}

.group + .group {
  margin-top: var(--app-space-8);
}

.group__head {
  display: flex;
  align-items: center;
  gap: var(--app-space-2);
  margin-bottom: var(--app-space-3);
}

.group__dot {
  width: 7px;
  height: 7px;
  border-radius: 2px;
  flex-shrink: 0;
}

.group__title {
  font-size: var(--app-fs-md);
  font-weight: 600;
  letter-spacing: -0.01em;
  color: var(--app-text-1);
}

.group__count {
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  font-variant-numeric: tabular-nums;
  padding: 0 6px;
  border-radius: 4px;
  background: var(--app-bg-subtle);
  line-height: 18px;
}

.group__line {
  flex: 1;
  height: 1px;
  background: var(--app-divider);
  margin-left: var(--app-space-1);
}

.site-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(268px, 1fr));
  gap: var(--app-space-3);
}

.skeleton-card {
  padding: var(--app-space-3) var(--app-space-4);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
  min-height: 78px;
}

.skeleton-card__inner {
  display: flex;
  gap: var(--app-space-3);
}

.skeleton-card__icon {
  width: 34px;
  height: 34px;
  border-radius: 8px;
  flex-shrink: 0;
}

.skeleton-card__text {
  flex: 1;
}

@media (max-width: 768px) {
  .site-grid {
    grid-template-columns: 1fr;
  }
}
</style>
