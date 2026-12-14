<script setup lang="ts">
import { Collection, Document, Grid, Plus, TrendCharts, Upload } from '@element-plus/icons-vue'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { fetchCategoriesWithSites, fetchRecentAuditLogs, fetchSystemStats } from '@/api/admin'
import type { AuditLog, Category, SystemStats } from '@/api/types'
import { actionLabel, formatDateTime, resourceLabel } from '@/utils/format'

const router = useRouter()

const loading = ref(true)
const stats = ref<SystemStats | null>(null)
const categories = ref<Category[]>([])
const recentLogs = ref<AuditLog[]>([])
const errorMessage = ref('')

const activeRate = computed(() => {
  const total = stats.value?.sites.total ?? 0
  if (!total) return 0
  return Math.round(((stats.value?.sites.active ?? 0) / total) * 100)
})

/** 分类站点数排序，取前 8 个做分布展示 */
const categoryDistribution = computed(() => {
  const list = categories.value
    .map((category) => ({ name: category.name, count: category.sites?.length ?? 0, color: category.color }))
    .sort((a, b) => b.count - a.count)

  const max = Math.max(...list.map((item) => item.count), 1)
  return list.slice(0, 8).map((item) => ({
    ...item,
    percent: Math.round((item.count / max) * 100),
  }))
})

async function loadData() {
  loading.value = true
  errorMessage.value = ''
  try {
    const [statsResult, categoryResult, logResult] = await Promise.all([
      fetchSystemStats(),
      fetchCategoriesWithSites(),
      fetchRecentAuditLogs(8),
    ])
    stats.value = statsResult
    categories.value = categoryResult ?? []
    recentLogs.value = logResult ?? []
  } catch (err) {
    errorMessage.value = (err as Error).message || '数据加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<template>
  <div v-loading="loading" class="dashboard">
    <el-alert
      v-if="errorMessage"
      :title="errorMessage"
      type="error"
      show-icon
      :closable="false"
      class="dashboard__alert"
    />

    <div class="stat-grid">
      <div class="stat-card">
        <div class="stat-card__icon"><el-icon><Grid /></el-icon></div>
        <div class="stat-card__body">
          <span class="stat-card__label">站点总数</span>
          <span class="stat-card__value">{{ stats?.sites.total ?? 0 }}</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-card__icon stat-card__icon--success"><el-icon><TrendCharts /></el-icon></div>
        <div class="stat-card__body">
          <span class="stat-card__label">已启用</span>
          <span class="stat-card__value">{{ stats?.sites.active ?? 0 }}</span>
          <span class="stat-card__hint">占比 {{ activeRate }}%</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-card__icon stat-card__icon--warning">
          <el-icon><Collection /></el-icon>
        </div>
        <div class="stat-card__body">
          <span class="stat-card__label">分类数量</span>
          <span class="stat-card__value">{{ stats?.categories.total ?? 0 }}</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-card__icon"><el-icon><Document /></el-icon></div>
        <div class="stat-card__body">
          <span class="stat-card__label">审计记录</span>
          <span class="stat-card__value">{{ stats?.audit.total ?? 0 }}</span>
        </div>
      </div>
    </div>

    <div class="dashboard-grid">
      <section class="panel">
        <header class="panel__head">
          <h2 class="panel__title">分类分布</h2>
          <el-button text type="primary" size="small" @click="router.push('/admin/categories')">
            管理分类
          </el-button>
        </header>

        <div v-if="categoryDistribution.length" class="distribution">
          <div v-for="item in categoryDistribution" :key="item.name" class="distribution__row">
            <span class="distribution__name">
              <span class="distribution__dot" :style="{ background: item.color }" />
              {{ item.name }}
            </span>
            <span class="distribution__bar">
              <span
                class="distribution__fill"
                :style="{ width: `${item.percent}%`, background: item.color }"
              />
            </span>
            <span class="distribution__count">{{ item.count }}</span>
          </div>
        </div>
        <el-empty v-else description="暂无分类数据" :image-size="72" />
      </section>

      <section class="panel">
        <header class="panel__head">
          <h2 class="panel__title">最近操作</h2>
          <el-button text type="primary" size="small" @click="router.push('/admin/audit')">
            查看全部
          </el-button>
        </header>

        <ul v-if="recentLogs.length" class="log-list">
          <li v-for="log in recentLogs" :key="log.id" class="log-item">
            <span class="log-item__action" :class="`is-${log.action.toLowerCase()}`">
              {{ actionLabel(log.action) }}
            </span>
            <span class="log-item__text">
              <template v-if="log.resource === 'auth'">
                {{ log.action === 'LOGIN' ? '管理员登录' : log.action === 'LOGOUT' ? '管理员登出' : '登录失败' }}
              </template>
              <template v-else>
                {{ resourceLabel(log.resource) }}
                <template v-if="log.resource_id">#{{ log.resource_id }}</template>
              </template>
            </span>
            <span class="log-item__time">{{ formatDateTime(log.created_at) }}</span>
          </li>
        </ul>
        <el-empty v-else description="暂无操作记录" :image-size="72" />
      </section>
    </div>

    <section class="panel">
      <header class="panel__head">
        <h2 class="panel__title">快捷操作</h2>
      </header>
      <div class="quick-actions">
        <button class="quick" type="button" @click="router.push('/admin/sites')">
          <el-icon class="quick__icon"><Plus /></el-icon>
          <span class="quick__title">添加站点</span>
          <span class="quick__desc">录入新的内部系统入口</span>
        </button>
        <button class="quick" type="button" @click="router.push('/admin/categories')">
          <el-icon class="quick__icon"><Collection /></el-icon>
          <span class="quick__title">整理分类</span>
          <span class="quick__desc">调整分类名称、颜色与顺序</span>
        </button>
        <button class="quick" type="button" @click="router.push('/admin/data')">
          <el-icon class="quick__icon"><Upload /></el-icon>
          <span class="quick__title">导入导出</span>
          <span class="quick__desc">批量迁移站点数据</span>
        </button>
        <button class="quick" type="button" @click="router.push('/admin/settings')">
          <el-icon class="quick__icon"><Grid /></el-icon>
          <span class="quick__title">品牌设置</span>
          <span class="quick__desc">更换 logo、站点名与页脚</span>
        </button>
      </div>
    </section>
  </div>
</template>

<style scoped lang="scss">
.dashboard {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-4);
}

.dashboard__alert {
  border-radius: var(--app-radius-sm);
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--app-space-4);
}

.stat-card {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  padding: var(--app-space-4) var(--app-space-5);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
}

.stat-card__icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  border-radius: 10px;
  background: var(--app-primary-soft);
  color: var(--app-primary);
  font-size: 18px;

  &--success {
    background: rgba(22, 163, 74, 0.1);
    color: var(--app-success);
  }

  &--warning {
    background: rgba(217, 119, 6, 0.1);
    color: var(--app-warning);
  }
}

.stat-card__body {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.stat-card__label {
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

.stat-card__value {
  font-size: var(--app-fs-2xl);
  font-weight: 600;
  line-height: 1.25;
  letter-spacing: -0.02em;
  color: var(--app-text-1);
  font-variant-numeric: tabular-nums;
}

.stat-card__hint {
  font-size: 11px;
  color: var(--app-text-3);
}

.dashboard-grid {
  display: grid;
  grid-template-columns: 1.15fr 1fr;
  gap: var(--app-space-4);
}

.panel {
  padding: var(--app-space-4) var(--app-space-5);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
}

.panel__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--app-space-3);
}

.panel__title {
  font-size: var(--app-fs-md);
  font-weight: 600;
  color: var(--app-text-1);
}

.distribution {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.distribution__row {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  font-size: var(--app-fs-sm);
}

.distribution__name {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 108px;
  flex-shrink: 0;
  color: var(--app-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.distribution__dot {
  width: 6px;
  height: 6px;
  border-radius: 2px;
  flex-shrink: 0;
}

.distribution__bar {
  flex: 1;
  height: 6px;
  background: var(--app-bg-subtle);
  border-radius: 3px;
  overflow: hidden;
}

.distribution__fill {
  display: block;
  height: 100%;
  border-radius: 3px;
  opacity: 0.75;
  transition: width 0.3s ease;
}

.distribution__count {
  width: 28px;
  text-align: right;
  color: var(--app-text-3);
  font-variant-numeric: tabular-nums;
}

.log-list {
  display: flex;
  flex-direction: column;
}

.log-item {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  padding: 8px 0;
  font-size: var(--app-fs-sm);
  border-bottom: 1px solid var(--app-divider);

  &:last-child {
    border-bottom: none;
  }
}

.log-item__action {
  flex-shrink: 0;
  padding: 1px 7px;
  font-size: 11px;
  border-radius: 4px;
  background: var(--app-bg-subtle);
  color: var(--app-text-2);

  &.is-create {
    background: rgba(22, 163, 74, 0.1);
    color: var(--app-success);
  }

  &.is-update {
    background: rgba(217, 119, 6, 0.1);
    color: var(--app-warning);
  }

  &.is-delete {
    background: rgba(220, 38, 38, 0.1);
    color: var(--app-danger);
  }
}

.log-item__text {
  flex: 1;
  min-width: 0;
  color: var(--app-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.log-item__time {
  flex-shrink: 0;
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  font-variant-numeric: tabular-nums;
}

.quick-actions {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--app-space-3);
}

.quick {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: var(--app-space-3) var(--app-space-4);
  text-align: left;
  background: var(--app-bg);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-sm);
  cursor: pointer;
  transition: border-color 0.16s ease, background-color 0.16s ease;

  .quick__icon {
    color: var(--app-primary);
    margin-bottom: 2px;
  }

  &:hover {
    border-color: color-mix(in srgb, var(--app-primary) 36%, var(--app-border));
    background: var(--app-surface);
  }
}

.quick__title {
  font-size: var(--app-fs-sm);
  font-weight: 600;
  color: var(--app-text-1);
}

.quick__desc {
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

@media (max-width: 1100px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .dashboard-grid {
    grid-template-columns: 1fr;
  }

  .quick-actions {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
