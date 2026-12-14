<script setup lang="ts">
import { Delete, Download, FolderOpened, Refresh, Upload } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { UploadFile, UploadRequestOptions } from 'element-plus'
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'

import {
  cleanBackups,
  deleteBackupFile,
  exportCSV,
  exportJSON,
  fetchBackupConfig,
  fetchBackupFiles,
  fetchBackupJob,
  fetchStorageConfig,
  importBackupFile,
  importFile,
  restoreBackup,
  startBackupJob,
  testStorageConnection,
  updateBackupConfig,
  updateStorageConfig,
} from '@/api/admin'
import type { ImportResult } from '@/api/admin'
import type { BackupConfig, BackupFile, BackupJob, StorageConfig } from '@/api/types'
import { formatDateTime } from '@/utils/format'

const activeTab = ref('transfer')

/* ------------------------------ 导入导出 ------------------------------ */
const exportingJSON = ref(false)
const exportingCSV = ref(false)

const pendingFile = ref<File | null>(null)
const overwrite = ref(false)
const importing = ref(false)
const importResult = ref<ImportResult | null>(null)

async function handleExport(type: 'json' | 'csv') {
  const flag = type === 'json' ? exportingJSON : exportingCSV
  flag.value = true
  try {
    await (type === 'json' ? exportJSON() : exportCSV())
    ElMessage.success('导出已开始下载')
  } catch (err) {
    ElMessage.error((err as Error).message || '导出失败')
  } finally {
    flag.value = false
  }
}

function handleFileChange(file: UploadFile) {
  pendingFile.value = file.raw ?? null
  importResult.value = null
}

function handleFileRemove() {
  pendingFile.value = null
  importResult.value = null
}

async function handleImport() {
  if (!pendingFile.value) {
    ElMessage.warning('请先选择要导入的文件')
    return
  }

  try {
    await ElMessageBox.confirm(
      overwrite.value
        ? '将导入文件并覆盖同名站点，确认继续？'
        : '将导入文件中的站点，已存在的同名站点会被跳过，确认继续？',
      '确认导入',
      { confirmButtonText: '开始导入', cancelButtonText: '取消' },
    )
  } catch {
    return
  }

  importing.value = true
  try {
    const result = await importFile(pendingFile.value, overwrite.value)
    importResult.value = result
    ElMessage.success(`导入完成：新增 ${result.imported_sites} 条`)
  } catch (err) {
    ElMessage.error((err as Error).message || '导入失败')
  } finally {
    importing.value = false
  }
}

/* ------------------------------ 备份与恢复 ------------------------------ */
const backup = reactive<BackupConfig>({
  enabled: false,
  time: '02:00',
  retention_days: 7,
  path: './backups',
})
const backupLoading = ref(false)
const backupSaving = ref(false)

const files = ref<BackupFile[]>([])
const filesLoading = ref(false)
const importName = ref('')

const job = ref<BackupJob | null>(null)
const running = ref(false)
let pollTimer: number | undefined

const progressStatus = computed(() =>
  job.value?.failed ? 'exception' : job.value?.done ? 'success' : undefined,
)

async function loadBackupConfig() {
  backupLoading.value = true
  try {
    const config = await fetchBackupConfig()
    Object.assign(backup, config)
  } catch (err) {
    ElMessage.error((err as Error).message || '读取备份配置失败')
  } finally {
    backupLoading.value = false
  }
}

async function saveBackupConfig() {
  backupSaving.value = true
  try {
    await updateBackupConfig({ ...backup })
    ElMessage.success('备份配置已保存')
  } catch (err) {
    ElMessage.error((err as Error).message || '保存失败')
  } finally {
    backupSaving.value = false
  }
}

async function loadFiles() {
  filesLoading.value = true
  try {
    files.value = await fetchBackupFiles()
  } catch (err) {
    ElMessage.error((err as Error).message || '读取备份列表失败')
  } finally {
    filesLoading.value = false
  }
}

function stopPolling() {
  if (pollTimer) {
    window.clearInterval(pollTimer)
    pollTimer = undefined
  }
}

/** 备份是异步任务，轮询进度直到结束 */
async function handleBackupNow() {
  if (running.value) return

  running.value = true
  job.value = null
  const startedAt = Date.now()

  try {
    const created = await startBackupJob()
    job.value = created

    pollTimer = window.setInterval(async () => {
      try {
        const latest = await fetchBackupJob(created.id)
        job.value = latest
        if (latest.done || latest.failed) {
          stopPolling()
          // 小库备份只需几十毫秒，进度条一闪而过看不出进行过，
          // 这里保证至少展示 1.2 秒，让操作有明确反馈
          const elapsed = Date.now() - startedAt
          await new Promise((resolve) => setTimeout(resolve, Math.max(0, 1200 - elapsed)))
          running.value = false
          if (latest.failed) {
            ElMessage.error(latest.message || '备份失败')
          } else {
            ElMessage.success(
              latest.remote_path ? `备份完成，已上传至 ${latest.remote_path}` : '备份完成',
            )
          }
          await loadFiles()
          // 完成状态展示 3 秒后收起，避免长期占位
          window.setTimeout(() => {
            if (job.value?.done || job.value?.failed) job.value = null
          }, 3000)
        }
      } catch {
        stopPolling()
        running.value = false
      }
    }, 600)
  } catch (err) {
    running.value = false
    ElMessage.error((err as Error).message || '备份启动失败')
  }
}

async function handleCleanBackups() {
  try {
    await ElMessageBox.confirm(
      `将删除超过 ${backup.retention_days} 天的备份文件，确认继续？`,
      '清理旧备份',
      { type: 'warning', confirmButtonText: '清理', cancelButtonText: '取消' },
    )
  } catch {
    return
  }

  try {
    await cleanBackups()
    ElMessage.success('清理完成')
    await loadFiles()
  } catch (err) {
    ElMessage.error((err as Error).message || '清理失败')
  }
}

async function handleDeleteFile(file: BackupFile) {
  try {
    await ElMessageBox.confirm(`确认删除备份「${file.name}」？该操作不可撤销。`, '删除备份', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }

  try {
    await deleteBackupFile(file.name)
    ElMessage.success('已删除')
    await loadFiles()
  } catch (err) {
    ElMessage.error((err as Error).message || '删除失败')
  }
}

async function handleRestore(file: BackupFile) {
  try {
    await ElMessageBox.confirm(
      `将用「${file.name}」覆盖当前所有站点、分类与系统配置，恢复前会自动保留一份当前数据。确认继续？`,
      '恢复数据',
      { type: 'warning', confirmButtonText: '确认恢复', cancelButtonText: '取消' },
    )
  } catch {
    return
  }

  const loading = ElMessage({ message: '正在恢复数据...', duration: 0, type: 'info' })
  try {
    await restoreBackup(file.name)
    loading.close()
    // 服务会用恢复后的数据库重启，留出重启时间再刷新页面
    ElMessage.success('恢复成功，服务重启中，页面将在数秒后刷新')
    window.setTimeout(() => window.location.reload(), 3500)
  } catch (err) {
    loading.close()
    ElMessage.error((err as Error).message || '恢复失败')
  }
}

async function handleImportBackup(options: UploadRequestOptions) {
  try {
    const result = await importBackupFile(options.file as File)
    importName.value = result.name
    ElMessage.success('备份文件已导入，可在列表中恢复')
    await loadFiles()
  } catch (err) {
    ElMessage.error((err as Error).message || '导入失败')
  }
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

/* ------------------------------ 对象存储 ------------------------------ */
const storage = reactive<StorageConfig>({
  enabled: false,
  provider: 's3',
  endpoint: '',
  bucket: '',
  region: '',
  access_key: '',
  prefix: 'backups/',
  keep_local: true,
  secret_key: '',
})
const storageLoading = ref(false)
const storageSaving = ref(false)
const storageTesting = ref(false)
const hasSecret = ref(false)

async function loadStorageConfig() {
  storageLoading.value = true
  try {
    const config = await fetchStorageConfig()
    Object.assign(storage, config)
    hasSecret.value = Boolean(config.has_secret)
    storage.secret_key = ''
  } catch (err) {
    ElMessage.error((err as Error).message || '读取对象存储配置失败')
  } finally {
    storageLoading.value = false
  }
}

async function saveStorageConfig() {
  storageSaving.value = true
  try {
    await updateStorageConfig({
      enabled: storage.enabled,
      provider: storage.provider,
      endpoint: storage.endpoint,
      bucket: storage.bucket,
      region: storage.region,
      access_key: storage.access_key,
      secret_key: storage.secret_key,
      prefix: storage.prefix,
      keep_local: storage.keep_local,
    })
    if (storage.secret_key) hasSecret.value = true
    storage.secret_key = ''
    ElMessage.success('对象存储配置已保存')
  } catch (err) {
    ElMessage.error((err as Error).message || '保存失败')
  } finally {
    storageSaving.value = false
  }
}

async function handleTestStorage() {
  storageTesting.value = true
  try {
    const result = await testStorageConnection({
      endpoint: storage.endpoint,
      bucket: storage.bucket,
      region: storage.region,
      access_key: storage.access_key,
      secret_key: storage.secret_key,
    })
    ElMessage.success(result.message || '连接成功')
  } catch (err) {
    ElMessage.error((err as Error).message || '连接失败')
  } finally {
    storageTesting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadBackupConfig(), loadFiles(), loadStorageConfig()])
})

onBeforeUnmount(stopPolling)
</script>

<template>
  <div class="data-view">
    <el-tabs v-model="activeTab" class="data-tabs">
      <!-- 导出 / 导入 -->
      <el-tab-pane label="导入导出" name="transfer">
        <div class="grid">
          <section class="panel">
            <header class="panel__head">
              <div>
                <h2 class="panel__title">导出数据</h2>
                <p class="panel__desc">用于迁移或留档，导出内容包含站点与分类</p>
              </div>
            </header>

            <div class="action-row">
              <button class="action-card" type="button" :disabled="exportingJSON" @click="handleExport('json')">
                <el-icon class="action-card__icon"><Download /></el-icon>
                <span class="action-card__title">导出 JSON</span>
                <span class="action-card__desc">完整结构，可再次导入</span>
              </button>

              <button class="action-card" type="button" :disabled="exportingCSV" @click="handleExport('csv')">
                <el-icon class="action-card__icon"><Download /></el-icon>
                <span class="action-card__title">导出 CSV</span>
                <span class="action-card__desc">仅站点，便于表格编辑</span>
              </button>
            </div>
          </section>

          <section class="panel">
            <header class="panel__head">
              <div>
                <h2 class="panel__title">导入数据</h2>
                <p class="panel__desc">支持 JSON 与 CSV，导入前请确认字段格式</p>
              </div>
            </header>

            <el-upload
              drag
              :auto-upload="false"
              :limit="1"
              accept=".json,.csv"
              :on-change="handleFileChange"
              :on-remove="handleFileRemove"
              class="uploader"
            >
              <el-icon class="uploader__icon"><Upload /></el-icon>
              <div class="uploader__text">拖拽文件到此处，或<em>点击选择</em></div>
              <div class="uploader__hint">仅支持 .json / .csv，单文件不超过 10MB</div>
            </el-upload>

            <div class="import-actions">
              <el-checkbox v-model="overwrite">覆盖已存在的同名站点</el-checkbox>
              <el-button type="primary" :loading="importing" :disabled="!pendingFile" @click="handleImport">
                开始导入
              </el-button>
            </div>

            <el-alert v-if="importResult" class="import-result" type="success" :closable="false" show-icon>
              <template #title>
                导入完成：新增 {{ importResult.imported_sites }} 条，跳过
                {{ importResult.skipped_sites }} 条，新建分类 {{ importResult.created_categories }} 个
              </template>
              <ul v-if="importResult.errors?.length" class="import-errors">
                <li v-for="(error, index) in importResult.errors.slice(0, 5)" :key="index">{{ error }}</li>
              </ul>
            </el-alert>
          </section>
        </div>
      </el-tab-pane>

      <!-- 备份与恢复 -->
      <el-tab-pane label="备份与恢复" name="backup">
        <section v-loading="backupLoading" class="panel">
          <header class="panel__head">
            <div>
              <h2 class="panel__title">备份策略</h2>
              <p class="panel__desc">备份为完整数据库快照，可直接用于恢复</p>
            </div>
            <div class="panel__actions">
              <el-button type="primary" :icon="Refresh" :loading="running" @click="handleBackupNow">
                {{ running ? '备份中…' : '立即备份' }}
              </el-button>
              <el-button @click="handleCleanBackups">清理旧备份</el-button>
            </div>
          </header>

          <div v-if="job" class="progress-box">
            <el-progress
              :percentage="job.percent"
              :status="progressStatus"
              :stroke-width="8"
              striped
              :striped-flow="!job.done && !job.failed"
            />
            <p class="progress-text">
              <span>{{ job.message || '处理中' }}</span>
              <span v-if="job.remote_path" class="progress-remote">已上传：{{ job.remote_path }}</span>
            </p>
          </div>

          <el-form :model="backup" label-width="100px" class="backup-form">
            <el-form-item label="定时备份">
              <el-switch v-model="backup.enabled" />
              <span class="form-hint">开启后每天在指定时间自动执行</span>
            </el-form-item>
            <el-form-item label="执行时间">
              <el-time-picker
                v-model="backup.time"
                value-format="HH:mm"
                format="HH:mm"
                placeholder="02:00"
                :disabled="!backup.enabled"
              />
            </el-form-item>
            <el-form-item label="保留天数">
              <el-input-number v-model="backup.retention_days" :min="1" :max="365" />
              <span class="form-hint">超过该天数的备份会被自动清理</span>
            </el-form-item>
            <el-form-item label="存储路径">
              <el-input v-model="backup.path" placeholder="./backups">
                <template #prefix><el-icon><FolderOpened /></el-icon></template>
              </el-input>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="backupSaving" @click="saveBackupConfig">保存配置</el-button>
            </el-form-item>
          </el-form>
        </section>

        <section class="panel panel--list">
          <header class="panel__head">
            <div>
              <h2 class="panel__title">备份文件</h2>
              <p class="panel__desc">可下载留存、恢复数据，或导入已有的 .db 备份</p>
            </div>
            <div class="panel__actions">
              <el-upload
                :show-file-list="false"
                :auto-upload="true"
                accept=".db"
                :http-request="handleImportBackup"
              >
                <el-button :icon="Upload">导入备份文件</el-button>
              </el-upload>
              <el-button :icon="Refresh" @click="loadFiles">刷新</el-button>
            </div>
          </header>

          <el-alert v-if="importName" type="success" :closable="false" show-icon class="import-tip">
            <template #title>已导入 {{ importName }}，可在下方列表中恢复</template>
          </el-alert>

          <el-table v-loading="filesLoading" :data="files" row-key="name" max-height="420">
            <el-table-column label="文件名" min-width="260">
              <template #default="{ row }">
                <span class="file-name">{{ row.name }}</span>
                <el-tag v-if="row.pre_restore" size="small" type="info" effect="plain" class="file-tag">
                  恢复前快照
                </el-tag>
                <el-tag v-else-if="row.imported" size="small" type="warning" effect="plain" class="file-tag">
                  导入
                </el-tag>
              </template>
            </el-table-column>

            <el-table-column label="大小" width="110">
              <template #default="{ row }">
                <span class="cell-muted">{{ formatSize(row.size) }}</span>
              </template>
            </el-table-column>

            <el-table-column label="创建时间" width="176">
              <template #default="{ row }">
                <span class="cell-time">{{ formatDateTime(row.mod_time) }}</span>
              </template>
            </el-table-column>

            <el-table-column label="操作" width="170" align="right">
              <template #default="{ row }">
                <el-button text size="small" type="primary" @click="handleRestore(row as BackupFile)">恢复</el-button>
                <el-button text size="small" type="danger" :icon="Delete" @click="handleDeleteFile(row as BackupFile)">
                  删除
                </el-button>
              </template>
            </el-table-column>

            <template #empty>
              <el-empty description="暂无备份文件" :image-size="72" />
            </template>
          </el-table>
        </section>
      </el-tab-pane>

      <!-- 对象存储 -->
      <el-tab-pane label="对象存储" name="storage">
        <section v-loading="storageLoading" class="panel">
          <header class="panel__head">
            <div>
              <h2 class="panel__title">备份异地存储</h2>
              <p class="panel__desc">
                支持 S3 协议的对象存储（AWS S3、阿里云 OSS、腾讯云 COS、MinIO），备份完成后自动上传
              </p>
            </div>
          </header>

          <el-form :model="storage" label-width="120px" class="storage-form">
            <el-form-item label="启用上传">
              <el-switch v-model="storage.enabled" />
              <span class="form-hint">关闭时仅保留本地备份</span>
            </el-form-item>

            <el-form-item label="接入方式">
              <el-select v-model="storage.provider" style="width: 240px">
                <el-option label="S3 兼容 / MinIO" value="s3" />
                <el-option label="阿里云 OSS" value="oss" />
                <el-option label="腾讯云 COS" value="cos" />
                <el-option label="AWS S3" value="aws" />
              </el-select>
            </el-form-item>

            <el-form-item label="Endpoint">
              <el-input
                v-model="storage.endpoint"
                placeholder="s3.oss-cn-hangzhou.aliyuncs.com 或 http://minio:9000"
              />
              <span class="form-hint">不带协议时默认 https，内网 MinIO 请显式写 http://</span>
            </el-form-item>

            <el-form-item label="存储桶">
              <el-input v-model="storage.bucket" placeholder="aiops-backup" style="width: 240px" />
            </el-form-item>

            <el-form-item label="Region">
              <el-input
                v-model="storage.region"
                placeholder="oss-cn-hangzhou（MinIO 可留空）"
                style="width: 240px"
              />
            </el-form-item>

            <el-form-item label="AccessKey">
              <el-input v-model="storage.access_key" placeholder="Access Key ID" />
            </el-form-item>

            <el-form-item label="SecretKey">
              <el-input
                v-model="storage.secret_key"
                type="password"
                show-password
                :placeholder="hasSecret ? '已保存，留空表示不修改' : 'Secret Access Key'"
              />
            </el-form-item>

            <el-form-item label="对象前缀">
              <el-input v-model="storage.prefix" placeholder="backups/" style="width: 240px" />
              <span class="form-hint">备份会以该前缀放在桶内</span>
            </el-form-item>

            <el-form-item label="保留本地">
              <el-switch v-model="storage.keep_local" />
              <span class="form-hint">关闭时上传成功后会删除本地文件</span>
            </el-form-item>

            <el-form-item>
              <el-button type="primary" :loading="storageSaving" @click="saveStorageConfig">保存配置</el-button>
              <el-button :loading="storageTesting" @click="handleTestStorage">测试连接</el-button>
            </el-form-item>
          </el-form>
        </section>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<style scoped lang="scss">
.data-view {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-4);
}

.data-tabs :deep(.el-tabs__header) {
  margin-bottom: var(--app-space-4);
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--app-space-4);
}

.panel {
  display: flex;
  flex-direction: column;
  padding: var(--app-space-4) var(--app-space-5);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius);

  &--list {
    margin-top: var(--app-space-4);
  }
}

.panel__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--app-space-4);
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

.panel__actions {
  display: flex;
  gap: var(--app-space-2);
  flex-shrink: 0;
}

.action-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--app-space-3);
  flex: 1;
}

.action-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  gap: 4px;
  min-height: 104px;
  padding: var(--app-space-4);
  background: var(--app-bg);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-sm);
  cursor: pointer;
  transition: border-color 0.16s ease, background-color 0.16s ease;

  &:hover:not(:disabled) {
    border-color: color-mix(in srgb, var(--app-primary) 36%, var(--app-border));
    background: var(--app-surface);
  }

  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.action-card__icon {
  font-size: 18px;
  color: var(--app-primary);
}

.action-card__title {
  font-size: var(--app-fs-sm);
  font-weight: 600;
  color: var(--app-text-1);
}

.action-card__desc {
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

.uploader {
  :deep(.el-upload-dragger) {
    padding: var(--app-space-6) var(--app-space-4);
    border-radius: var(--app-radius-sm);
    border-color: var(--app-border);
    background: var(--app-bg);

    &:hover {
      border-color: var(--app-primary);
    }
  }
}

.uploader__icon {
  font-size: 26px;
  color: var(--app-text-3);
  margin-bottom: 6px;
}

.uploader__text {
  font-size: var(--app-fs-sm);
  color: var(--app-text-2);

  em {
    color: var(--app-primary);
    font-style: normal;
  }
}

.uploader__hint {
  margin-top: 4px;
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

.import-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--app-space-3);
  margin-top: var(--app-space-3);
  flex-wrap: wrap;
}

.import-result,
.import-tip {
  margin-bottom: var(--app-space-3);
  border-radius: var(--app-radius-sm);
}

.import-errors {
  margin-top: 4px;
  font-size: var(--app-fs-xs);
  color: var(--app-danger);
  list-style: disc;
  padding-left: 16px;
}

.progress-box {
  margin-bottom: var(--app-space-4);
  padding: var(--app-space-3) var(--app-space-4);
  background: var(--app-bg);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-sm);
}

.progress-text {
  display: flex;
  justify-content: space-between;
  gap: var(--app-space-3);
  margin-top: 8px;
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  flex-wrap: wrap;
}

.progress-remote {
  font-family: var(--app-font-mono);
  color: var(--app-text-2);
}

.backup-form,
.storage-form {
  max-width: 680px;

  :deep(.el-input),
  :deep(.el-input-number),
  :deep(.el-date-editor) {
    width: 240px;
  }
}

.form-hint {
  margin-left: var(--app-space-3);
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  line-height: 1.6;
}

.file-name {
  font-family: var(--app-font-mono);
  font-size: var(--app-fs-xs);
  color: var(--app-text-1);
}

.file-tag {
  margin-left: 8px;
}

.cell-time,
.cell-muted {
  font-size: var(--app-fs-xs);
  color: var(--app-text-2);
  font-variant-numeric: tabular-nums;
}

@media (max-width: 1000px) {
  .grid {
    grid-template-columns: 1fr;
  }

  .panel__head {
    flex-direction: column;
  }
}
</style>
