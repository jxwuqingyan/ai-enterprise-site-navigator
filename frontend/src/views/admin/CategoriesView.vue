<script setup lang="ts">
import { Bottom, Delete, Edit, Plus, Star, Top } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { computed, onMounted, reactive, ref } from 'vue'

import {
  createCategory,
  deleteCategory,
  fetchCategoriesWithSites,
  reorderCategories,
  setDefaultCategory,
  updateCategory,
} from '@/api/admin'
import type { Category } from '@/api/types'

const loading = ref(false)
const saving = ref(false)
const categories = ref<Category[]>([])

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref()
const form = reactive({ name: '', color: '#2563EB', icon: 'folder' })

const PRESET_COLORS = [
  '#2563EB',
  '#0EA5E9',
  '#10B981',
  '#84CC16',
  '#F59E0B',
  '#EF4444',
  '#8B5CF6',
  '#EC4899',
  '#14B8A6',
  '#6B7280',
]

const rules = {
  name: [
    { required: true, message: '请输入分类名称', trigger: 'blur' },
    { max: 50, message: '名称不超过 50 个字符', trigger: 'blur' },
  ],
  color: [{ required: true, message: '请选择分类颜色', trigger: 'change' }],
}

/** 站点数直接来自分类内联的 sites，避免额外请求一次全量站点列表 */
const siteCountMap = computed(() => {
  const map = new Map<number, number>()
  categories.value.forEach((category) => {
    map.set(category.id, category.sites?.length ?? 0)
  })
  return map
})

const orderedCategories = computed(() =>
  [...categories.value].sort((a, b) => {
    if (a.is_default !== b.is_default) return a.is_default ? -1 : 1
    return a.order - b.order
  }),
)

async function loadData() {
  loading.value = true
  try {
    const categoryList = await fetchCategoriesWithSites()
    categories.value = categoryList ?? []
  } catch (err) {
    ElMessage.error((err as Error).message || '加载分类失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.name = ''
  form.color = PRESET_COLORS[0]
  form.icon = 'folder'
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

function openEdit(category: Category) {
  editingId.value = category.id
  form.name = category.name
  form.color = category.color
  form.icon = category.icon || 'folder'
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

async function handleSubmit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  saving.value = true
  try {
    if (editingId.value) {
      await updateCategory(editingId.value, { ...form })
      ElMessage.success('分类已更新')
    } else {
      await createCategory({ ...form })
      ElMessage.success('分类已创建')
    }
    dialogVisible.value = false
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function handleDelete(category: Category) {
  if (category.is_default) {
    ElMessage.warning('默认分类不可删除')
    return
  }

  const count = siteCountMap.value.get(category.id) ?? 0
  try {
    await ElMessageBox.confirm(
      count
        ? `「${category.name}」下有 ${count} 个站点，删除后这些站点会移动到默认分类。`
        : `确认删除分类「${category.name}」？`,
      '删除分类',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' },
    )
  } catch {
    return
  }

  try {
    await deleteCategory(category.id)
    ElMessage.success('已删除')
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '删除失败')
  }
}

async function handleSetDefault(category: Category) {
  try {
    await setDefaultCategory(category.id)
    ElMessage.success(`已将「${category.name}」设为默认分类`)
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '设置失败')
  }
}

async function moveCategory(category: Category, direction: -1 | 1) {
  const list = orderedCategories.value
  const index = list.findIndex((item) => item.id === category.id)
  const targetIndex = index + direction
  if (index === -1 || targetIndex < 0 || targetIndex >= list.length) return

  const orders = list.map((item, position) => ({ id: item.id, order: position + 1 }))
  ;[orders[index], orders[targetIndex]] = [orders[targetIndex], orders[index]]

  try {
    await reorderCategories(orders)
    ElMessage.success('排序已更新')
    await loadData()
  } catch (err) {
    ElMessage.error((err as Error).message || '排序失败')
  }
}

onMounted(loadData)
</script>

<template>
  <div class="categories">
    <div class="toolbar">
      <div class="toolbar__meta">
        共 <strong>{{ categories.length }}</strong> 个分类，前台按下方顺序展示
      </div>
      <el-button type="primary" :icon="Plus" @click="openCreate">添加分类</el-button>
    </div>

    <div v-loading="loading" class="category-grid">
      <article v-for="(category, index) in orderedCategories" :key="category.id" class="category-card">
        <div class="category-card__head">
          <span class="category-card__dot" :style="{ background: category.color }" />
          <h3 class="category-card__name">{{ category.name }}</h3>
          <el-tag v-if="category.is_default" size="small" type="info" effect="plain">默认</el-tag>
        </div>

        <div class="category-card__meta">
          <span class="category-card__count">{{ siteCountMap.get(category.id) ?? 0 }} 个站点</span>
          <span class="category-card__sort">排序 {{ index + 1 }}</span>
        </div>

        <div class="category-card__actions">
          <el-button text size="small" :icon="Edit" @click="openEdit(category)">编辑</el-button>
          <el-button
            v-if="!category.is_default"
            text
            size="small"
            :icon="Star"
            @click="handleSetDefault(category)"
          >
            设为默认
          </el-button>
          <el-button
            v-if="!category.is_default"
            text
            size="small"
            type="danger"
            :icon="Delete"
            @click="handleDelete(category)"
          >
            删除
          </el-button>

          <span class="category-card__move">
            <el-button
              text
              size="small"
              :icon="Top"
              :disabled="index === 0"
              @click="moveCategory(category, -1)"
            />
            <el-button
              text
              size="small"
              :icon="Bottom"
              :disabled="index === orderedCategories.length - 1"
              @click="moveCategory(category, 1)"
            />
          </span>
        </div>
      </article>

      <el-empty
        v-if="!loading && !categories.length"
        class="category-grid__empty"
        description="暂无分类，点击右上角「添加分类」开始"
      />
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="editingId ? '编辑分类' : '添加分类'"
      width="440px"
      destroy-on-close
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="form.name" placeholder="例如：监控告警" maxlength="50" />
        </el-form-item>

        <el-form-item label="分类颜色" prop="color">
          <div class="color-field">
            <el-color-picker v-model="form.color" />
            <div class="color-presets">
              <button
                v-for="color in PRESET_COLORS"
                :key="color"
                type="button"
                class="color-presets__item"
                :class="{ 'is-active': form.color.toLowerCase() === color.toLowerCase() }"
                :style="{ background: color }"
                :title="color"
                @click="form.color = color"
              />
            </div>
          </div>
        </el-form-item>

        <p class="form-hint">颜色用于前台分组标识与分类标签，建议同类系统使用相近色系。</p>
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
.categories {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-4);
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--app-space-4);
}

.toolbar__meta {
  font-size: var(--app-fs-sm);
  color: var(--app-text-3);

  strong {
    color: var(--app-text-1);
    font-variant-numeric: tabular-nums;
  }
}

.category-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: var(--app-space-3);
  min-height: 120px;
}

.category-grid__empty {
  grid-column: 1 / -1;
}

.category-card {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-2);
  padding: var(--app-space-4);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
  transition: border-color 0.16s ease, box-shadow 0.16s ease;

  &:hover {
    border-color: color-mix(in srgb, var(--app-primary) 30%, var(--app-border));
    box-shadow: var(--app-shadow-xs);
  }
}

.category-card__head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.category-card__dot {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  flex-shrink: 0;
}

.category-card__name {
  font-size: var(--app-fs-md);
  font-weight: 600;
  color: var(--app-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.category-card__meta {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

.category-card__actions {
  display: flex;
  align-items: center;
  gap: 2px;
  margin-top: auto;
  padding-top: var(--app-space-2);
  border-top: 1px solid var(--app-divider);

  :deep(.el-button) {
    margin-left: 0;
    padding: 4px 6px;
    font-size: 12px;
  }
}

.category-card__move {
  margin-left: auto;
  display: inline-flex;
}

.color-field {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-2);
  width: 100%;
}

.color-presets {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.color-presets__item {
  width: 20px;
  height: 20px;
  border-radius: 5px;
  border: 2px solid transparent;
  cursor: pointer;
  padding: 0;
  transition: transform 0.12s ease, border-color 0.12s ease;

  &:hover {
    transform: scale(1.08);
  }

  &.is-active {
    border-color: var(--app-text-1);
  }
}

.form-hint {
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  line-height: 1.6;
}

@media (max-width: 900px) {
  .category-grid {
    grid-template-columns: 1fr;
  }
}
</style>
