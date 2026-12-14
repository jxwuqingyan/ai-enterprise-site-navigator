<script setup lang="ts">
import { Delete, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { computed, onMounted, ref } from 'vue'

import { cleanupAuditLogs, fetchAuditLogs, fetchSystemStats } from '@/api/admin'
import type { AuditLog, SystemStats } from '@/api/types'
import {
  ACTION_TAGS,
  actionLabel,
  formatAuditDetails,
  formatDateTime,
  resourceLabel,
} from '@/utils/format'

const loading = ref(false)
const logs = ref<AuditLog[]>([])
const total = ref(0)

const keyword = ref('')
const action = ref('')
const resource = ref('')
const currentPage = ref(1)
const pageSize = ref(20)

const stats = ref<SystemStats | null>(null)
const cleaning = ref(false)

const actionSummary = computed(() => {
  const byAction = stats.value?.audit.by_action ?? {}
  return [
    { label: '创建', value: byAction.CREATE ?? 0, type: 'success' as const },
    { label: '更新', value: byAction.UPDATE ?? 0, type: 'warning' as const },
    { label: '删除', value: byAction.DELETE ?? 0, type: 'danger' as const },
    { label: '登录', value: byAction.LOGIN ?? 0, type: 'info' as const },
  ]
})

async function loadLogs() {
  loading.value = true
  try {
    const offset = (currentPage.value - 1) * pageSize.value
    const result = await fetchAuditLogs({
      limit: pageSize.value,
      offset,
      query: keyword.value.trim() || undefined,
      action: action.value || undefined,
      resource: resource.value || undefined,
    })
    logs.value = result.items
    total.value = result.meta?.total ?? result.items.length
  } catch (err) {
    ElMessage.error((err as Error).message || '加载日志失败')
  } finally {
    loading.value = false
  }
}

async function loadStats() {
  try {
    stats.value = await fetchSystemStats()
  } catch {
    // 统计失败不影响列表使用
  }
}

function handleSearch() {
  currentPage.value = 1
  loadLogs()
}

function handleReset() {
  keyword.value = ''
  action.value = ''
  resource.value = ''
  currentPage.value = 1
  loadLogs()
}

function handlePageChange(page: number) {
  currentPage.value = page
  loadLogs()
}

async function handleCleanup() {
  let days = 30
  try {
    const result = await ElMessageBox.prompt('清理多少天之前的日志？', '清理审计日志', {
      confirmButtonText: '清理',
      cancelButtonText: '取消',
      inputValue: '30',
      inputPattern: /^[1-9]\d{0,3}$/,
      inputErrorMessage: '请输入 1-9999 之间的整数',
    })
    days = Number(result.value)
  } catch {
    return
  }

  cleaning.value = true
  try {
    await cleanupAuditLogs(days)
    ElMessage.success(`已清理 ${days} 天前的日志`)
    currentPage.value = 1
    await Promise.all([loadLogs(), loadStats()])
  } catch (err) {
    ElMessage.error((err as Error).message || '清理失败')
  } finally {
    cleaning.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadLogs(), loadStats()])
})
</script>

<template>
  <div class="audit">
    <div class="summary">
      <div class="summary__item">
        <span class="summary__label">日志总数</span>
        <span class="summary__value">{{ stats?.audit.total ?? 0 }}</span>
      </div>
      <div v-for="item in actionSummary" :key="item.label" class="summary__item">
        <span class="summary__label">{{ item.label }}</span>
        <span class="summary__value" :class="item.value ? `is-${item.type}` : 'is-zero'">
          {{ item.value }}
        </span>
      </div>
    </div>

    <div class="toolbar">
      <el-input
        v-model="keyword"
        class="toolbar__search"
        placeholder="搜索操作详情"
        :prefix-icon="Search"
        clearable
        @keyup.enter="handleSearch"
        @clear="handleSearch"
      />
      <el-select v-model="action" class="toolbar__select" placeholder="全部操作" clearable>
        <el-option label="全部操作" value="" />
        <el-option label="创建" value="CREATE" />
        <el-option label="更新" value="UPDATE" />
        <el-option label="删除" value="DELETE" />
        <el-option label="登录" value="LOGIN" />
        <el-option label="登出" value="LOGOUT" />
      </el-select>
      <el-select v-model="resource" class="toolbar__select" placeholder="全部资源" clearable>
        <el-option label="全部资源" value="" />
        <el-option label="站点" value="site" />
        <el-option label="分类" value="category" />
        <el-option label="认证" value="auth" />
        <el-option label="系统" value="system" />
      </el-select>

      <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
      <el-button :icon="Refresh" @click="handleReset">重置</el-button>

      <span class="toolbar__spacer" />
      <el-button :icon="Delete" :loading="cleaning" @click="handleCleanup">清理旧日志</el-button>
    </div>

    <div class="table-wrap">
      <el-table v-loading="loading" :data="logs" row-key="id">
        <el-table-column label="时间" width="176">
          <template #default="{ row }">
            <span class="cell-time">{{ formatDateTime(row.created_at) }}</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="96">
          <template #default="{ row }">
            <el-tag size="small" :type="ACTION_TAGS[row.action] || 'info'" effect="light">
              {{ actionLabel(row.action) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="资源" width="110">
          <template #default="{ row }">
            {{ resourceLabel(row.resource) }}
            <span v-if="row.resource_id" class="cell-id">#{{ row.resource_id }}</span>
          </template>
        </el-table-column>

        <el-table-column label="详情" min-width="280" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="cell-muted">{{ formatAuditDetails(row.details) }}</span>
          </template>
        </el-table-column>

        <el-table-column label="IP 地址" width="140">
          <template #default="{ row }">
            <span class="cell-mono">{{ row.ip || '—' }}</span>
          </template>
        </el-table-column>

        <template #empty>
          <el-empty description="暂无日志记录" :image-size="80" />
        </template>
      </el-table>

      <div class="pagination">
        <el-pagination
          :current-page="currentPage"
          :page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          background
          @current-change="handlePageChange"
        />
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.audit {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-4);
}

.summary {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: var(--app-space-3);
}

.summary__item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--app-space-3) var(--app-space-4);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
}

.summary__label {
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

.summary__value {
  font-size: var(--app-fs-xl);
  font-weight: 600;
  color: var(--app-text-1);
  font-variant-numeric: tabular-nums;

  &.is-zero { color: var(--app-text-3); }
  &.is-success { color: var(--app-success); }
  &.is-warning { color: var(--app-warning); }
  &.is-danger { color: var(--app-danger); }
}

.toolbar {
  display: flex;
  align-items: center;
  gap: var(--app-space-2);
  flex-wrap: wrap;
}

.toolbar__search {
  width: 240px;
}

.toolbar__select {
  width: 130px;
}

.toolbar__spacer {
  flex: 1;
}

.table-wrap {
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
  overflow: hidden;

  :deep(.el-table__inner-wrapper::before) {
    display: none;
  }
}

.cell-time,
.cell-mono {
  font-family: var(--app-font-mono);
  font-size: var(--app-fs-xs);
  color: var(--app-text-2);
  font-variant-numeric: tabular-nums;
}

.cell-id {
  color: var(--app-text-3);
  font-size: var(--app-fs-xs);
}

.cell-muted {
  color: var(--app-text-3);
  font-size: var(--app-fs-sm);
}

.pagination {
  display: flex;
  justify-content: flex-end;
  padding: var(--app-space-3) var(--app-space-4);
  border-top: 1px solid var(--app-divider);
}

@media (max-width: 1100px) {
  .summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 900px) {
  .toolbar__search,
  .toolbar__select {
    width: 100%;
  }
}
</style>
