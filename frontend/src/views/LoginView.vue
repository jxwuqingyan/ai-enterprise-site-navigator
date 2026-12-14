<script setup lang="ts">
import { Lock } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { login } from '@/api'
import { ApiError, setToken } from '@/api/client'
import type { LoginResult } from '@/api/types'
import BrandMark from '@/components/BrandMark.vue'
import { loadSiteSetting, siteSetting } from '@/stores/site-config'

const router = useRouter()
const route = useRoute()

const formRef = ref()
const form = reactive({ password: '' })
const submitting = ref(false)
const errorMessage = ref('')

const rules = {
  password: [{ required: true, message: '请输入管理员密码', trigger: 'blur' }],
}

const year = new Date().getFullYear()

const subtitle = computed(() => siteSetting.value.site_subtitle || '企业内网资源统一入口')

onMounted(async () => {
  await loadSiteSetting()
})

/** 依据后端错误码给出更具体的中文提示，而不是直接抛出 code */
function resolveErrorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) return '登录失败，请稍后重试'

  if (err.code === 'ACCOUNT_LOCKED') {
    const details = err.details as { remaining_time?: number } | undefined
    const minutes = details?.remaining_time ? Math.ceil(details.remaining_time / 60) : 5
    return `尝试次数过多，请 ${minutes} 分钟后再试`
  }

  if (err.code === 'INVALID_CREDENTIALS') {
    const details = err.details as { remaining_attempts?: number } | undefined
    if (typeof details?.remaining_attempts === 'number' && details.remaining_attempts > 0) {
      return `密码错误，还可尝试 ${details.remaining_attempts} 次`
    }
    return '密码错误'
  }

  return err.message
}

async function handleSubmit() {
  if (!formRef.value) return

  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  errorMessage.value = ''

  try {
    const result = await login(form.password)
    persistSession(result)
    ElMessage.success('登录成功')
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/admin'
    router.replace(redirect)
  } catch (err) {
    errorMessage.value = resolveErrorMessage(err)
  } finally {
    submitting.value = false
  }
}

function persistSession(result: LoginResult) {
  setToken(result.token)
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <div class="login-brand">
        <BrandMark :name="siteSetting.site_name" :logo-url="siteSetting.logo_url" :size="44" :radius="11" />
        <h1 class="login-brand__name">{{ siteSetting.site_name }}</h1>
        <p class="login-brand__desc">{{ subtitle }}</p>
      </div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        class="login-form"
        @submit.prevent="handleSubmit"
      >
        <el-form-item prop="password">
          <el-input
            v-model="form.password"
            type="password"
            size="large"
            placeholder="请输入管理员密码"
            show-password
            :prefix-icon="Lock"
            autocomplete="current-password"
            @keyup.enter="handleSubmit"
          />
        </el-form-item>

        <el-alert
          v-if="errorMessage"
          class="login-error"
          :title="errorMessage"
          type="error"
          :closable="false"
          show-icon
        />

        <el-button
          type="primary"
          size="large"
          class="login-submit"
          :loading="submitting"
          native-type="submit"
        >
          {{ submitting ? '正在登录' : '登 录' }}
        </el-button>
      </el-form>

      <p class="login-hint">仅限管理员访问，操作将被记录到审计日志</p>
    </div>

    <footer class="login-footer">
      <router-link to="/" class="login-back">返回导航首页</router-link>
      <span class="login-footer__sep">·</span>
      <span>© {{ year }} {{ siteSetting.site_name }}</span>
    </footer>
  </div>
</template>

<style scoped lang="scss">
.login-page {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: var(--app-space-6);
  background:
    radial-gradient(circle at 50% 0%, var(--app-primary-soft) 0%, transparent 55%),
    var(--app-bg);
}

.login-card {
  width: 100%;
  max-width: 392px;
  padding: var(--app-space-8) var(--app-space-8) var(--app-space-6);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-lg);
  box-shadow: var(--app-shadow-md);
}

.login-brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  margin-bottom: var(--app-space-8);
}

.login-brand__name {
  margin-top: var(--app-space-4);
  font-size: var(--app-fs-xl);
  font-weight: 600;
  letter-spacing: -0.02em;
  color: var(--app-text-1);
}

.login-brand__desc {
  margin-top: 6px;
  font-size: var(--app-fs-sm);
  color: var(--app-text-3);
  line-height: 1.5;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: var(--app-space-2);
}

.login-error {
  margin-top: 2px;
  border-radius: var(--app-radius-sm);
}

.login-submit {
  width: 100%;
  margin-top: var(--app-space-3);
  height: 42px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.login-hint {
  margin-top: var(--app-space-6);
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  text-align: center;
  line-height: 1.6;
}

.login-footer {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: var(--app-space-8);
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
}

.login-back {
  color: var(--app-text-2);
  transition: color 0.16s ease;

  &:hover {
    color: var(--app-primary);
  }
}

.login-footer__sep {
  color: var(--app-border-strong);
}
</style>
