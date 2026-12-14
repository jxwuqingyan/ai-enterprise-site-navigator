<script setup lang="ts">
import { Delete, Picture, Upload } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { UploadRequestOptions } from 'element-plus'
import { onMounted, reactive, ref, watch } from 'vue'

import { fetchSiteSetting, updateSiteSetting, uploadBranding } from '@/api'
import { changePassword } from '@/api/admin'
import type { SystemSetting } from '@/api/types'
import { applySettingLocally, siteSetting } from '@/stores/site-config'
import { formatDateTime } from '@/utils/format'
import { applyPrimaryColor } from '@/stores/theme'

const PRESET_COLORS = ['#2563EB', '#0EA5E9', '#10B981', '#F59E0B', '#EF4444', '#8B5CF6', '#EC4899', '#111827']

const loading = ref(false)
const saving = ref(false)
const logoUploading = ref(false)
const faviconUploading = ref(false)

const form = reactive<SystemSetting>({
  id: 1,
  site_name: '',
  site_subtitle: '',
  logo_url: '',
  favicon_url: '',
  primary_color: '#2563EB',
  footer_text: '',
  icp_number: '',
  police_number: '',
  show_clock: true,
  updated_at: '',
})

const brandFormRef = ref()
const brandRules = {
  site_name: [{ required: true, message: '请输入站点名称', trigger: 'blur' }],
  primary_color: [{ required: true, message: '请选择主色', trigger: 'change' }],
}

const passwordFormRef = ref()
const passwordForm = reactive({ current: '', next: '', confirm: '' })
const passwordSaving = ref(false)
const passwordRules = {
  current: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
  next: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '新密码至少 6 位', trigger: 'blur' },
  ],
  confirm: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_rule: unknown, value: string, callback: (error?: Error) => void) => {
        if (value !== passwordForm.next) callback(new Error('两次输入的密码不一致'))
        else callback()
      },
      trigger: 'blur',
    },
  ],
}

// 编辑主色时实时预览，未保存也不会影响其他页面
watch(
  () => form.primary_color,
  (color) => {
    if (color) applyPrimaryColor(color)
  },
)

async function loadSetting() {
  loading.value = true
  try {
    const setting = await fetchSiteSetting()
    Object.assign(form, setting)
  } catch (err) {
    ElMessage.error((err as Error).message || '读取配置失败')
  } finally {
    loading.value = false
  }
}

async function persist(showSuccess: boolean) {
  saving.value = true
  try {
    const updated = await updateSiteSetting({
      site_name: form.site_name,
      site_subtitle: form.site_subtitle,
      logo_url: form.logo_url,
      favicon_url: form.favicon_url,
      primary_color: form.primary_color,
      footer_text: form.footer_text,
      icp_number: form.icp_number,
      police_number: form.police_number,
      show_clock: form.show_clock,
    })
    Object.assign(form, updated)
    applySettingLocally(updated)
    if (showSuccess) ElMessage.success('设置已保存，前台已同步更新')
    return true
  } catch (err) {
    ElMessage.error((err as Error).message || '保存失败')
    return false
  } finally {
    saving.value = false
  }
}

async function handleSave() {
  const valid = await brandFormRef.value?.validate().catch(() => false)
  if (!valid) return
  await persist(true)
}

/** 上传品牌图片：成功后先写入表单，保存时再落库 */
async function handleBrandUpload(options: UploadRequestOptions, kind: 'logo' | 'favicon') {
  const uploading = kind === 'logo' ? logoUploading : faviconUploading
  uploading.value = true
  try {
    const result = await uploadBranding(options.file as File, kind)
    if (kind === 'logo') form.logo_url = result.url
    else form.favicon_url = result.url

    // 上传即保存，后台换 logo 不需要再点一次保存
    const ok = await persist(false)
    ElMessage.success(ok ? '图片已更新并生效' : '图片已上传，但保存失败，请点击「保存设置」重试')
  } catch (err) {
    ElMessage.error((err as Error).message || '上传失败')
  } finally {
    uploading.value = false
  }
}

// 模板中不写类型标注，统一在脚本内包装上传处理器
const uploadLogo = (options: UploadRequestOptions) => handleBrandUpload(options, 'logo')
const uploadFavicon = (options: UploadRequestOptions) => handleBrandUpload(options, 'favicon')

function removeBrand(kind: 'logo' | 'favicon') {
  if (kind === 'logo') form.logo_url = ''
  else form.favicon_url = ''
  ElMessage.info('已移除，保存后生效')
}

async function handleChangePassword() {
  const valid = await passwordFormRef.value?.validate().catch(() => false)
  if (!valid) return

  passwordSaving.value = true
  try {
    await changePassword(passwordForm.current, passwordForm.next)
    ElMessage.success('密码已更新，请牢记新密码')
    passwordForm.current = ''
    passwordForm.next = ''
    passwordForm.confirm = ''
    passwordFormRef.value?.clearValidate()
  } catch (err) {
    ElMessage.error((err as Error).message || '修改失败')
  } finally {
    passwordSaving.value = false
  }
}

onMounted(async () => {
  await loadSetting()
  // 以服务端配置为准重置主色，避免预览态残留
  applyPrimaryColor(form.primary_color)
  if (!form.logo_url) form.logo_url = siteSetting.value.logo_url
})
</script>

<template>
  <div v-loading="loading" class="settings">
    <section class="panel">
      <header class="panel__head">
        <h2 class="panel__title">品牌配置</h2>
        <p class="panel__desc">影响前台展示的站点名称、标识与配色</p>
      </header>

      <el-form ref="brandFormRef" :model="form" :rules="brandRules" label-width="110px" class="brand-form">
        <el-form-item label="站点名称" prop="site_name">
          <el-input v-model="form.site_name" maxlength="100" placeholder="例如：AIOps 内部导航" />
        </el-form-item>

        <el-form-item label="副标题">
          <el-input v-model="form.site_subtitle" maxlength="200" placeholder="一句话说明站点用途" />
        </el-form-item>

        <el-form-item label="站点 Logo">
          <div class="brand-upload">
            <div class="brand-preview">
              <img v-if="form.logo_url" :src="form.logo_url" alt="logo" />
              <span v-else class="brand-preview__empty">
                <el-icon><Picture /></el-icon>
              </span>
            </div>

            <div class="brand-upload__actions">
              <el-upload
                :show-file-list="false"
                :auto-upload="true"
                accept=".png,.jpg,.jpeg,.svg,.webp"
                :http-request="uploadLogo"
              >
                <el-button :icon="Upload" :loading="logoUploading">上传 Logo</el-button>
              </el-upload>
              <el-button v-if="form.logo_url" text type="danger" :icon="Delete" @click="removeBrand('logo')">
                移除
              </el-button>
              <span class="form-hint">建议正方形透明背景，PNG/SVG，2MB 以内</span>
            </div>
          </div>
        </el-form-item>

        <el-form-item label="浏览器图标">
          <div class="brand-upload">
            <div class="brand-preview brand-preview--sm">
              <img v-if="form.favicon_url" :src="form.favicon_url" alt="favicon" />
              <span v-else class="brand-preview__empty">
                <el-icon><Picture /></el-icon>
              </span>
            </div>

            <div class="brand-upload__actions">
              <el-upload
                :show-file-list="false"
                :auto-upload="true"
                accept=".png,.svg,.ico,.webp"
                :http-request="uploadFavicon"
              >
                <el-button :icon="Upload" :loading="faviconUploading">上传图标</el-button>
              </el-upload>
              <el-button
                v-if="form.favicon_url"
                text
                type="danger"
                :icon="Delete"
                @click="removeBrand('favicon')"
              >
                移除
              </el-button>
              <span class="form-hint">留空则沿用 Logo 或默认图标</span>
            </div>
          </div>
        </el-form-item>

        <el-form-item label="品牌主色" prop="primary_color">
          <div class="color-field">
            <el-color-picker v-model="form.primary_color" />
            <div class="color-presets">
              <button
                v-for="color in PRESET_COLORS"
                :key="color"
                type="button"
                class="color-presets__item"
                :class="{ 'is-active': form.primary_color.toLowerCase() === color.toLowerCase() }"
                :style="{ background: color }"
                :title="color"
                @click="form.primary_color = color"
              />
            </div>
          </div>
          <span class="form-hint">用于按钮、选中态与链接高亮，深色模式下会自动提亮</span>
        </el-form-item>

        <el-form-item label="显示时间">
          <el-switch v-model="form.show_clock" />
          <span class="form-hint">在前台顶栏显示当前日期、星期与时间</span>
        </el-form-item>

        <el-form-item label="页脚文案">
          <el-input
            v-model="form.footer_text"
            maxlength="200"
            placeholder="© 2026 Power By AIOpsTeam"
          />
          <span class="form-hint">显示在页脚左侧，与备案号同行展示</span>
        </el-form-item>

        <el-form-item label="ICP 备案号">
          <el-input v-model="form.icp_number" maxlength="100" placeholder="浙ICP备 xxxxxxxx 号" />
          <span class="form-hint">填写后自动链接到工信部备案查询</span>
        </el-form-item>

        <el-form-item label="公安备案号">
          <el-input
            v-model="form.police_number"
            maxlength="150"
            placeholder="浙公网安备 33010000000000 号"
          />
          <span class="form-hint">选填，留空则不展示</span>
        </el-form-item>

        <el-form-item>
          <el-button type="primary" :loading="saving" @click="handleSave">保存设置</el-button>
          <el-button @click="loadSetting">重置</el-button>
        </el-form-item>
      </el-form>
    </section>

    <div class="grid">
      <section class="panel">
        <header class="panel__head">
          <h2 class="panel__title">修改密码</h2>
          <p class="panel__desc">修改后当前会话仍然有效，其他会话需要重新登录</p>
        </header>

        <el-form
          ref="passwordFormRef"
          :model="passwordForm"
          :rules="passwordRules"
          label-width="96px"
          class="password-form"
        >
          <el-form-item label="当前密码" prop="current">
            <el-input v-model="passwordForm.current" type="password" show-password />
          </el-form-item>
          <el-form-item label="新密码" prop="next">
            <el-input v-model="passwordForm.next" type="password" show-password />
          </el-form-item>
          <el-form-item label="确认新密码" prop="confirm">
            <el-input v-model="passwordForm.confirm" type="password" show-password />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="passwordSaving" @click="handleChangePassword">
              更新密码
            </el-button>
          </el-form-item>
        </el-form>
      </section>

      <section class="panel">
        <header class="panel__head">
          <h2 class="panel__title">系统信息</h2>
          <p class="panel__desc">当前运行环境与技术栈</p>
        </header>

        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="后端框架">Go + Fiber</el-descriptions-item>
          <el-descriptions-item label="前端框架">Vue 3 + Element Plus</el-descriptions-item>
          <el-descriptions-item label="数据存储">SQLite</el-descriptions-item>
          <el-descriptions-item label="最后更新">
            {{ formatDateTime(form.updated_at) }}
          </el-descriptions-item>
        </el-descriptions>
      </section>
    </div>
  </div>
</template>

<style scoped lang="scss">
.settings {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-4);
}

.panel {
  padding: var(--app-space-4) var(--app-space-5);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);
}

.panel__head {
  margin-bottom: var(--app-space-4);
}

.panel__title {
  font-size: var(--app-fs-md);
  font-weight: 600;
  color: var(--app-text-1);
}

.panel__desc {
  margin-top: 2px;
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

.brand-form,
.password-form {
  max-width: 680px;
}

.brand-upload {
  display: flex;
  align-items: center;
  gap: var(--app-space-4);
}

.brand-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 56px;
  height: 56px;
  border: 1px solid var(--app-border);
  border-radius: 12px;
  background: var(--app-bg);
  overflow: hidden;
  flex-shrink: 0;

  img {
    width: 100%;
    height: 100%;
    object-fit: contain;
  }

  &--sm {
    width: 40px;
    height: 40px;
    border-radius: 10px;
  }
}

.brand-preview__empty {
  color: var(--app-text-3);
  font-size: 18px;
}

.brand-upload__actions {
  display: flex;
  align-items: center;
  gap: var(--app-space-2);
  flex-wrap: wrap;
}

.color-field {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
  flex-wrap: wrap;
}

.color-presets {
  display: flex;
  gap: 8px;
}

.color-presets__item {
  width: 18px;
  height: 18px;
  padding: 0;
  border-radius: 4px;
  border: 2px solid transparent;
  cursor: pointer;
  transition: transform 0.12s ease;

  &:hover {
    transform: scale(1.1);
  }

  &.is-active {
    border-color: var(--app-text-1);
  }
}

.form-hint {
  margin-left: var(--app-space-3);
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  line-height: 1.6;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--app-space-4);
}

@media (max-width: 1000px) {
  .grid {
    grid-template-columns: 1fr;
  }

  .brand-form,
  .password-form {
    max-width: none;
  }
}
</style>
