<script setup lang="ts">
import { Bottom, Delete, Edit, Picture, Plus, Search, Top, Upload } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { UploadRequestOptions } from 'element-plus'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'

import {
  batchDeleteSites,
  createSite,
  deleteSite,
  fetchAllCategories,
  fetchAllSites,
  reorderSites,
  updateSite,
} from '@/api/admin'
import { uploadBranding } from '@/api'
import type { Category, Site, SitePayload } from '@/api/types'
import SiteFavicon from '@/components/SiteFavicon.vue'
import { hostOf } from '@/utils/format'

const loading = ref(false)
const saving = ref(false)
const sites = ref<Site[]>([])
const categories = ref<Category[]>([])

const keyword = ref('')
const categoryFilter = ref<number | ''>('')
const currentPage = ref(1)
const pageSize = ref(20)
const selectedIds = ref<number[]>([])

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref()
const form = reactive<SitePayload>({
  name: '',
  url: '',
  description: '',
  category_id: 0,
  icon_url: '',
  is_active: true,
})
const iconUploading = ref(false)

// 窄屏用 v-if 真正移除次要列：CSS 隐藏会让 el-table 的列宽计算失真
const isNarrow = ref(false)
function updateViewport() {
  isNarrow.value = window.innerWidth <= 768
}
onMounted(() => {
  updateViewport()
  window.addEventListener('resize', updateViewport)
})
onBeforeUnmount(() => window.removeEventListener('resize', updateViewport))

// 窄屏用 v-if 真正移除次要列：CSS 隐藏会让 el-table 的列宽计算失真


const rules = {
  name: [
    { required: true, message: '请输入站点名称', trigger: 'blur' },
    { max: 100, message: '名称不超过 100 个字符', trigger: 'blur' },
  ],
  url: [
    { required: true, message: '请输入站点地址', trigger: 'blur' },
    {
      pattern: /^https?:\/\/.+/i,
      message: '需以 http:// 或 https:// 开头',
      trigger: 'blur',
    },
  ],
  category_id: [{ required: true, message: '请选择分类', trigger: 'change' }],
  description: [{ max: 500, message: '描述不超过 500 个字符', trigger: 'blur' }],
}

const categoryMap = computed(() => {
  const map = new Map<number, Category>()
  categories.value.forEach((category) => map.set(category.id, category))
  return map
})

const filteredSites = computed(() => {
  const needle = keyword.value.trim().toLowerCase()
  return sites.value
    .filter((site) => {
      if (categoryFilter.value !== '' && site.category_id !== categoryFilter.value) return false
      if (!needle) return true
      return (
        site.name.toLowerCase().includes(needle) ||
        site.url.toLowerCase().includes(needle) ||
        (site.description || '').toLowerCase().includes(needle)
      )
    })
    .sort((a, b) => {
      if (a.category_id !== b.category_id) return a.category_id - b.category_id
      return a.order - b.order
    })
})

const pagedSites = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredSites.value.slice(start, start + pageSize.value)
})

// 过滤条件变化后回到第一页，避免停留在越界页码
watch([keyword, categoryFilter], () => {
  currentPage.value = 1
})

async function loadData() {
  loading.value = true
  try {
    const [siteList, categoryList] = await Promise.all([fetchAllSites(), fetchAllCategories()])
    sites.value = siteList ?? []
    categories.value = categoryList ?? []
    selectedIds.value = []
  } catch (err) {
    ElMessage.error((err as Error).message || '加载站点失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.name = ''
  form.url = ''
  form.description = ''
  form.category_id = categories.value[0]?.id ?? 0
  form.icon_url = ''
  form.is_active = true
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

function openEdit(site: Site) {
  editingId.value = site.id
  form.name = site.name
  form.url = site.url
  form.description = site.description || ''
  form.category_id = site.category_id
  form.icon_url = site.icon_url || ''
  // 显式带上当前状态，避免后端整体覆盖时把启用态重置
  form.is_active = site.is_active
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  saving.value = true
  try {
    if (editingId.value) {
      await updateSite(editingId.value, { ...form })
      ElMessage.success('站点已更新')
    } else {
      await createSite({ ...form })
      ElMessage.success('站点已创建')
    }
    dialogVisible.value = false
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function handleIconUpload(options: UploadRequestOptions) {
  iconUploading.value = true
  try {
    const result = await uploadBranding(options.file as File, 'site-icon')
    form.icon_url = result.url
    ElMessage.success('图标已上传')
  } catch (err) {
    ElMessage.error((err as Error).message || '上传失败')
  } finally {
    iconUploading.value = false
  }
}

async function handleDelete(site: Site) {
  try {
    await ElMessageBox.confirm(`确认删除站点「${site.name}」？该操作不可撤销。`, '删除站点', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }

  try {
    await deleteSite(site.id)
    ElMessage.success('已删除')
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '删除失败')
  }
}

async function handleBatchDelete() {
  if (!selectedIds.value.length) return

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selectedIds.value.length} 个站点？该操作不可撤销。`,
      '批量删除',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' },
    )
  } catch {
    return
  }

  try {
    await batchDeleteSites(selectedIds.value)
    ElMessage.success('已批量删除')
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '批量删除失败')
  }
}

function handleSelectionChange(rows: Site[]) {
  selectedIds.value = rows.map((row) => row.id)
}

/**
 * 上移/下移：按分类内新顺序生成完整 orders 数组提交，
 * 避免逐条更新站点内容（后端排序走独立接口）。
 */
async function moveSite(site: Site, direction: -1 | 1) {
  const siblings = filteredSites.value.filter((item) => item.category_id === site.category_id)
  const index = siblings.findIndex((item) => item.id === site.id)
  const targetIndex = index + direction
  if (index === -1 || targetIndex < 0 || targetIndex >= siblings.length) return

  const orders = siblings.map((item, position) => ({ id: item.id, order: position + 1 }))
  ;[orders[index], orders[targetIndex]] = [orders[targetIndex], orders[index]]

  try {
    await reorderSites(orders)
    ElMessage.success('排序已更新')
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '排序失败')
  }
}

onMounted(loadData)
</script>

<template>
  <div class="sites">
    <div class="toolbar">
      <div class="toolbar__left">
        <el-button type="primary" :icon="Plus" @click="openCreate">添加站点</el-button>
        <el-button
          v-if="!isNarrow"
          type="danger"
          plain
          :icon="Delete"
          :disabled="!selectedIds.length"
          @click="handleBatchDelete"
        >
          批量删除{{ selectedIds.length ? `（${selectedIds.length}）` : '' }}
        </el-button>
      </div>

      <div class="toolbar__right">
        <el-input
          v-model="keyword"
          class="toolbar__search"
          placeholder="搜索名称、地址或描述"
          :prefix-icon="Search"
          clearable
        />
        <el-select v-model="categoryFilter" class="toolbar__select" placeholder="全部分类" clearable>
          <el-option label="全部分类" value="" />
          <el-option
            v-for="category in categories"
            :key="category.id"
            :label="category.name"
            :value="category.id"
          />
        </el-select>
      </div>
    </div>

    <!-- 窄屏用卡片列表：el-table 在手机宽度下列宽分配不可靠，操作按钮易被裁到屏幕外 -->
    <div v-if="isNarrow" class="site-list">
      <article v-for="site in pagedSites" :key="site.id" class="site-item">
        <SiteFavicon :url="site.url" :name="site.name" :icon-url="site.icon_url" :size="32" />

        <div class="site-item__body">
          <span class="site-item__name">{{ site.name }}</span>
          <a class="site-item__host" :href="site.url" target="_blank" rel="noopener">
            {{ hostOf(site.url) }}
          </a>
        </div>

        <el-tag
          v-if="categoryMap.get(site.category_id)"
          size="small"
          effect="light"
          :style="{
            color: categoryMap.get(site.category_id)?.color,
            background: `${categoryMap.get(site.category_id)?.color}1a`,
            borderColor: 'transparent',
          }"
        >
          {{ categoryMap.get(site.category_id)?.name }}
        </el-tag>

        <div class="site-item__actions">
          <el-button text size="small" type="primary" :icon="Edit" @click="openEdit(site)" />
          <el-button text size="small" type="danger" :icon="Delete" @click="handleDelete(site)" />
        </div>
      </article>

      <el-empty v-if="!pagedSites.length" description="暂无站点" :image-size="72" />

      <div v-if="filteredSites.length > pageSize" class="pagination">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="filteredSites.length"
          layout="prev, pager, next"
          small
          background
        />
      </div>
    </div>

    <div v-else class="table-wrap">
      <el-table
        v-loading="loading"
        :data="pagedSites"
        row-key="id"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="44" />

        <el-table-column label="站点" :min-width="isNarrow ? 196 : 200">
          <template #default="{ row }">
            <div class="cell-site-wrap">
              <SiteFavicon :url="row.url" :name="row.name" :icon-url="row.icon_url" :size="28" />
              <div class="cell-site">
                <span class="cell-site__name">{{ row.name }}</span>
                <div class="cell-site__meta">
                  <a class="cell-site__host" :href="row.url" target="_blank" rel="noopener">
                    {{ hostOf(row.url) }}
                  </a>
                  <el-tag
                    v-if="isNarrow && categoryMap.get(row.category_id)"
                    size="small"
                    effect="light"
                    class="cell-category"
                    :style="{
                      color: categoryMap.get(row.category_id)?.color,
                      background: `${categoryMap.get(row.category_id)?.color}1a`,
                      borderColor: 'transparent',
                    }"
                  >
                    {{ categoryMap.get(row.category_id)?.name }}
                  </el-tag>
                </div>
              </div>
              <el-tag
                v-if="isNarrow && categoryMap.get(row.category_id)"
                size="small"
                effect="light"
                class="cell-category"
                :style="{
                  color: categoryMap.get(row.category_id)?.color,
                  background: `${categoryMap.get(row.category_id)?.color}1a`,
                  borderColor: 'transparent',
                }"
              >
                {{ categoryMap.get(row.category_id)?.name }}
              </el-tag>
            </div>
          </template>
        </el-table-column>

        <el-table-column v-if="!isNarrow" label="分类" width="130">
          <template #default="{ row }">
            <el-tag
              v-if="categoryMap.get(row.category_id)"
              size="small"
              effect="light"
              :style="{
                color: categoryMap.get(row.category_id)?.color,
                background: `${categoryMap.get(row.category_id)?.color}1a`,
                borderColor: 'transparent',
              }"
            >
              {{ categoryMap.get(row.category_id)?.name }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column v-if="!isNarrow" label="描述" min-width="220" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="cell-muted">{{ row.description || '—' }}</span>
          </template>
        </el-table-column>

        <el-table-column v-if="!isNarrow" label="排序" width="110" align="center">
          <template #default="{ row }">
            <el-button-group>
              <el-button size="small" :icon="Top" @click="moveSite(row as Site, -1)" />
              <el-button size="small" :icon="Bottom" @click="moveSite(row as Site, 1)" />
            </el-button-group>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="168" align="right">
          <template #default="{ row }">
            <div class="row-actions">
              <el-button
                text
                size="small"
                type="primary"
                :icon="Edit"
                :title="`编辑 ${row.name}`"
                @click="openEdit(row as Site)"
              >
                <span v-if="!isNarrow">编辑</span>
              </el-button>
              <el-button
                text
                size="small"
                type="danger"
                :icon="Delete"
                :title="`删除 ${row.name}`"
                @click="handleDelete(row as Site)"
              >
                <span v-if="!isNarrow">删除</span>
              </el-button>
            </div>
          </template>
        </el-table-column>

        <template #empty>
          <el-empty description="暂无站点，点击右上角「添加站点」开始" :image-size="80" />
        </template>
      </el-table>

      <div v-if="filteredSites.length > pageSize" class="pagination">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="filteredSites.length"
          layout="total, prev, pager, next"
          background
        />
      </div>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="editingId ? '编辑站点' : '添加站点'"
      width="520px"
      destroy-on-close
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="站点名称" prop="name">
          <el-input v-model="form.name" placeholder="例如：Kubernetes 控制台" maxlength="100" />
        </el-form-item>

        <el-form-item label="站点地址" prop="url">
          <el-input v-model="form.url" placeholder="https://console.example.internal" />
        </el-form-item>

        <el-form-item label="站点图标">
          <div class="icon-field">
            <SiteFavicon
              :url="form.url"
              :name="form.name || '站'"
              :icon-url="form.icon_url"
              :size="40"
            />
            <el-upload
              :show-file-list="false"
              :auto-upload="true"
              accept=".png,.jpg,.jpeg,.svg,.webp,.ico"
              :http-request="handleIconUpload"
            >
              <el-button :icon="Upload" :loading="iconUploading">上传图标</el-button>
            </el-upload>
            <el-button v-if="form.icon_url" text type="danger" @click="form.icon_url = ''">
              移除
            </el-button>
            <el-button v-else text :icon="Picture" @click="form.icon_url = ''">使用默认</el-button>
          </div>
          <span class="field-hint">
            留空时自动读取站点的 favicon，仍不可用则显示站点首字标识
          </span>
        </el-form-item>

        <el-form-item label="所属分类" prop="category_id">
          <el-select v-model="form.category_id" placeholder="请选择分类" style="width: 100%">
            <el-option
              v-for="category in categories"
              :key="category.id"
              :label="category.name"
              :value="category.id"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="描述" prop="description">
          <el-input
            v-model="form.description"
            type="textarea"
            :rows="3"
            maxlength="500"
            show-word-limit
            placeholder="一句话说明这个系统的用途，方便同事识别"
          />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="handleSubmit">
          {{ editingId ? '保存' : '创建' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped lang="scss">
.sites {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-4);
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--app-space-4);
  flex-wrap: wrap;
}

.toolbar__left,
.toolbar__right {
  display: flex;
  align-items: center;
  gap: var(--app-space-2);
}

.toolbar__search {
  width: 240px;
}

.toolbar__select {
  width: 150px;
}

.table-wrap {
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
  overflow: hidden;

  :deep(.el-table) {
    background: transparent;
  }

  :deep(.el-table__inner-wrapper::before) {
    display: none;
  }

  /* 压缩行高：站点信息为两行，默认内边距会让每行偏高 */
  :deep(.el-table__cell) {
    padding: 7px 0;
  }
}

.row-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 2px;

  :deep(.el-button) {
    margin-left: 0;
  }
}

.cell-site-wrap {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
}

/* el-table 的 .cell 不会裁剪自定义内容，这里补齐，否则长域名会把列撑宽 */
.table-wrap :deep(.el-table .cell) {
  overflow: hidden;
}

.cell-site {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  flex: 1;
  overflow: hidden;
}

.cell-site__meta {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;

  /* 域名允许收缩，否则会把列撑宽导致操作按钮跑出屏幕 */
  .cell-site__host {
    flex: 1;
    min-width: 0;
  }
}

.cell-category {
  flex-shrink: 0;
}

.icon-field {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  flex-wrap: wrap;
}

.field-hint {
  display: block;
  margin-top: 4px;
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  line-height: 1.5;
}

.cell-site__name {
  font-weight: 500;
  color: var(--app-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cell-site__host {
  font-size: 11px;
  color: var(--app-text-3);
  font-family: var(--app-font-mono);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;

  &:hover {
    color: var(--app-primary);
  }
}

.cell-muted {
  color: var(--app-text-3);
  font-size: var(--app-fs-sm);
}

.site-list {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-2);
}

.site-item {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  padding: var(--app-space-3) var(--app-space-4);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
}

.site-item__body {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.site-item__name {
  font-size: var(--app-fs-sm);
  font-weight: 500;
  color: var(--app-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.site-item__host {
  font-size: 11px;
  font-family: var(--app-font-mono);
  color: var(--app-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.site-item__actions {
  display: flex;
  flex-shrink: 0;
  gap: 2px;

  :deep(.el-button) {
    margin-left: 0;
    padding: 4px 6px;
  }
}

.site-list {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-2);
}

.site-item {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  padding: var(--app-space-3) var(--app-space-4);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
}

.site-item__body {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.site-item__name {
  font-size: var(--app-fs-sm);
  font-weight: 500;
  color: var(--app-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.site-item__host {
  font-size: 11px;
  font-family: var(--app-font-mono);
  color: var(--app-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.site-item__actions {
  display: flex;
  flex-shrink: 0;
  gap: 2px;

  :deep(.el-button) {
    margin-left: 0;
    padding: 4px 6px;
  }
}

.pagination {
  display: flex;
  justify-content: flex-end;
  padding: var(--app-space-3) var(--app-space-4);
  border-top: 1px solid var(--app-divider);
}

@media (max-width: 768px) {
  .table-wrap {
    overflow-x: auto;
    -webkit-overflow-scrolling: touch;
  }

  .table-wrap :deep(.el-table) {
    min-width: 460px;
  }
}

@media (max-width: 768px) {
  .table-wrap {
    overflow-x: auto;
    -webkit-overflow-scrolling: touch;
  }

  .table-wrap :deep(.el-table) {
    min-width: 460px;
  }
}

@media (max-width: 900px) {
  .toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .toolbar__search,
  .toolbar__select {
    width: 100%;
  }

  .toolbar__right {
    flex-wrap: wrap;
  }
}




</style>
