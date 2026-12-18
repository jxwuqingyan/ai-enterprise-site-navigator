<script setup lang="ts">
import {
  ArrowDown,
  Collection,
  DataLine,
  Document,
  Expand,
  Fold,
  Grid,
  Lock,
  Moon,
  Setting,
  Sunny,
  SwitchButton,
} from '@element-plus/icons-vue'
import { ElMessageBox } from 'element-plus'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { logout } from '@/api'
import { clearToken } from '@/api/client'
import BrandMark from '@/components/BrandMark.vue'
import { siteSetting } from '@/stores/site-config'
import { isDark, refreshThemeColors, toggleTheme } from '@/stores/theme'

const route = useRoute()
const router = useRouter()

const collapsed = ref(false)
const mobileOpen = ref(false)
const isMobile = ref(false)

const menus = [
  { path: '/admin/dashboard', label: '仪表盘', icon: DataLine },
  { path: '/admin/sites', label: '站点管理', icon: Grid },
  { path: '/admin/categories', label: '分类管理', icon: Collection },
  { path: '/admin/data', label: '数据管理', icon: Document },
  { path: '/admin/audit', label: '审计日志', icon: Lock },
  { path: '/admin/settings', label: '系统设置', icon: Setting },
]

// 路由懒加载的 chunk 在首次切换时才下载。空闲时预取全部后台 chunk，
// 点击菜单时组件已在本地，不会出现「下载 chunk → 空白 → 渲染」的闪烁。
const routeChunks: Record<string, () => Promise<unknown>> = {
  '/admin/dashboard': () => import('@/views/admin/DashboardView.vue'),
  '/admin/sites': () => import('@/views/admin/SitesView.vue'),
  '/admin/categories': () => import('@/views/admin/CategoriesView.vue'),
  '/admin/data': () => import('@/views/admin/DataView.vue'),
  '/admin/audit': () => import('@/views/admin/AuditView.vue'),
  '/admin/settings': () => import('@/views/admin/SettingsView.vue'),
}

const prefetched = new Set<string>()

function prefetchRoute(path: string) {
  if (prefetched.has(path)) return
  prefetched.add(path)
  routeChunks[path]?.().catch(() => prefetched.delete(path))
}

function prefetchAllRoutes() {
  Object.keys(routeChunks).forEach(prefetchRoute)
}

const currentTitle = computed(
  () => menus.find((menu) => menu.path === route.path)?.label ?? '管理后台',
)

function updateViewport() {
  isMobile.value = window.innerWidth < 900
  if (!isMobile.value) mobileOpen.value = false
}

let idleHandle: number | undefined

onMounted(() => {
  updateViewport()
  window.addEventListener('resize', updateViewport)
  // 首屏渲染完再预取，不与当前页的数据请求抢带宽
  if (typeof window.requestIdleCallback === 'function') {
    idleHandle = window.requestIdleCallback(() => prefetchAllRoutes())
  } else {
    idleHandle = window.setTimeout(prefetchAllRoutes, 600)
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', updateViewport)
  if (idleHandle !== undefined) {
    window.cancelIdleCallback?.(idleHandle)
    window.clearTimeout(idleHandle)
  }
})

function handleToggleTheme() {
  toggleTheme()
  refreshThemeColors(siteSetting.value.primary_color)
}

async function handleLogout() {
  try {
    await ElMessageBox.confirm('确认退出登录？', '退出登录', {
      confirmButtonText: '退出',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }

  await logout()
  clearToken()
  router.replace({ name: 'login' })
}
</script>

<template>
  <div class="admin-shell">
    <aside
      class="sidebar"
      :class="{ 'is-collapsed': collapsed && !isMobile, 'is-open': mobileOpen }"
    >
      <div class="sidebar__brand">
        <BrandMark :name="siteSetting.site_name" :logo-url="siteSetting.logo_url" :size="30" />
        <span class="sidebar__brand-text">{{ siteSetting.site_name }}</span>
      </div>

      <el-menu
        :default-active="route.path"
        :collapse="collapsed && !isMobile"
        :collapse-transition="false"
        class="sidebar__menu"
        router
      >
        <el-menu-item
          v-for="menu in menus"
          :key="menu.path"
          :index="menu.path"
          :title="menu.label"
          @mouseenter="prefetchRoute(menu.path)"
        >
          <el-icon><component :is="menu.icon" /></el-icon>
          <span class="menu-label">{{ menu.label }}</span>
        </el-menu-item>
      </el-menu>

      <div class="sidebar__footer">
        <a class="sidebar__back" href="/" target="_blank" rel="noopener">
          <el-icon><Expand /></el-icon>
          <span class="sidebar__back-text">查看前台</span>
        </a>
      </div>
    </aside>

    <div v-if="mobileOpen" class="sidebar-mask" @click="mobileOpen = false" />

    <div class="admin-main">
      <header class="admin-header">
        <div class="admin-header__left">
          <button
            class="icon-button"
            type="button"
            :title="isMobile ? '打开菜单' : collapsed ? '展开侧栏' : '收起侧栏'"
            @click="isMobile ? (mobileOpen = true) : (collapsed = !collapsed)"
          >
            <el-icon :size="17"><Fold v-if="!collapsed || isMobile" /><Expand v-else /></el-icon>
          </button>
          <h1 class="admin-header__title">{{ currentTitle }}</h1>
        </div>

        <div class="admin-header__right">
          <button
            class="icon-button"
            type="button"
            :title="isDark ? '切换到浅色模式' : '切换到深色模式'"
            @click="handleToggleTheme"
          >
            <el-icon :size="16">
              <Sunny v-if="isDark" />
              <Moon v-else />
            </el-icon>
          </button>

          <el-dropdown trigger="click">
            <button class="account" type="button">
              <span class="account__avatar">A</span>
              <span class="account__name">管理员</span>
              <el-icon :size="12"><ArrowDown /></el-icon>
            </button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="router.push('/admin/settings')">
                  <el-icon><Setting /></el-icon> 系统设置
                </el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">
                  <el-icon><SwitchButton /></el-icon> 退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <main class="admin-content">
        <router-view v-slot="{ Component }">
          <!-- 缓存已访问视图：切换时不再销毁重建、不重新拉数据、不闪 loading 遮罩 -->
          <KeepAlive>
            <component :is="Component" />
          </KeepAlive>
        </router-view>
      </main>
    </div>
  </div>
</template>

<style scoped lang="scss">
.admin-shell {
  display: flex;
  min-height: 100vh;
  background: var(--app-bg);
}

.sidebar {
  position: sticky;
  top: 0;
  display: flex;
  flex-direction: column;
  width: 216px;
  height: 100vh;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--app-surface);
  border-right: 1px solid var(--app-border);
  /* 侧栏展开/收起近乎瞬时：宽度动画会让文字被边界"逐渐揭开"，
     观感上像是文字慢慢浮现；这里压到 60ms，肉眼接近直接切换 */
  transition: width 0.06s linear;
  z-index: 30;

  &.is-collapsed {
    width: 64px;
  }

  /* 菜单文字随折叠一起淡出，避免侧栏收缩时被裁成半个字 */
  &.is-collapsed .menu-label {
    opacity: 0;
  }
}

.sidebar__brand {
  display: flex;
  align-items: center;
  gap: 10px;
  height: var(--app-header-height);
  padding: 0 16px;
  border-bottom: 1px solid var(--app-divider);
  overflow: hidden;
}

.sidebar__brand-text {
  max-width: 150px;
  font-size: var(--app-fs-base);
  font-weight: 600;
  color: var(--app-text-1);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 展开时文字直接到位；收起时同样瞬时隐藏，避免被父级裁成半个字 */
.sidebar.is-collapsed .sidebar__brand-text {
  opacity: 0;
}

.menu-label {
  margin-left: 8px;
  white-space: nowrap;
}

.sidebar__menu {
  flex: 1;
  padding: 8px;
  border-right: none;
  background: transparent;

  :deep(.el-menu-item) {
    height: 38px;
    line-height: 38px;
    margin-bottom: 2px;
    border-radius: var(--app-radius-sm);
    color: var(--app-text-2);
    font-size: var(--app-fs-sm);
    overflow: hidden;


    &:hover {
      background: var(--app-bg-subtle);
      color: var(--app-text-1);
    }

    &.is-active {
      background: var(--app-primary-soft);
      color: var(--app-primary);
      font-weight: 500;
    }
  }

}

.sidebar__footer {
  padding: 12px;
  border-top: 1px solid var(--app-divider);
}

.sidebar__back {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  font-size: var(--app-fs-xs);
  color: var(--app-text-3);
  border-radius: var(--app-radius-sm);
  white-space: nowrap;
  overflow: hidden;

  &:hover {
    background: var(--app-bg-subtle);
    color: var(--app-primary);
  }
}

.sidebar__back-text {
  max-width: 80px;
  overflow: hidden;
  white-space: nowrap;
}

.sidebar.is-collapsed .sidebar__back-text {
  opacity: 0;
}

.sidebar-mask {
  position: fixed;
  inset: 0;
  background: rgba(16, 24, 40, 0.45);
  z-index: 25;
}

.admin-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.admin-header {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: var(--app-header-height);
  padding: 0 var(--app-space-6);
  background: color-mix(in srgb, var(--app-surface) 90%, transparent);
  backdrop-filter: saturate(180%) blur(12px);
  border-bottom: 1px solid var(--app-border);
}

.admin-header__left {
  display: flex;
  align-items: center;
  gap: var(--app-space-3);
}

.admin-header__title {
  font-size: var(--app-fs-lg);
  font-weight: 600;
  letter-spacing: -0.01em;
}

.admin-header__right {
  display: flex;
  align-items: center;
  gap: var(--app-space-2);
}

.icon-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  color: var(--app-text-2);
  background: transparent;
  border: 1px solid transparent;
  border-radius: var(--app-radius-sm);
  cursor: pointer;

  &:hover {
    color: var(--app-text-1);
    background: var(--app-bg-subtle);
    border-color: var(--app-border);
  }
}

.account {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 8px 4px 4px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: var(--app-radius-sm);
  cursor: pointer;
  color: var(--app-text-2);

  &:hover {
    background: var(--app-bg-subtle);
    border-color: var(--app-border);
  }
}

.account__avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  background: var(--app-primary-soft);
  color: var(--app-primary);
  font-size: 12px;
  font-weight: 600;
}

.account__name {
  font-size: var(--app-fs-sm);
}

.admin-content {
  flex: 1;
  /* 页面切换期间内容区不塌陷，避免高度骤变带来的视觉跳动 */
  min-height: calc(100vh - var(--app-header-height));
  padding: var(--app-space-6);
}

@media (max-width: 900px) {
  .sidebar {
    position: fixed;
    left: 0;
    top: 0;
    width: 216px;
    transform: translateX(-100%);
    transition: transform 0.2s ease;
    box-shadow: var(--app-shadow-md);

    &.is-open {
      transform: translateX(0);
    }
  }

  .admin-header {
    padding: 0 var(--app-space-4);
  }

  .admin-content {
    padding: var(--app-space-4);
  }

  .account__name {
    display: none;
  }
}
</style>
