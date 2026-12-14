import { createRouter, createWebHistory } from 'vue-router'

import { getToken, setUnauthorizedHandler } from '@/api/client'
import { siteSetting } from '@/stores/site-config'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('@/views/HomeView.vue'),
      meta: { title: '导航' },
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
      meta: { title: '登录' },
    },
    {
      path: '/admin',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '', redirect: '/admin/dashboard' },
        {
          path: 'dashboard',
          name: 'admin-dashboard',
          component: () => import('@/views/admin/DashboardView.vue'),
          meta: { title: '仪表盘' },
        },
        {
          path: 'sites',
          name: 'admin-sites',
          component: () => import('@/views/admin/SitesView.vue'),
          meta: { title: '站点管理' },
        },
        {
          path: 'categories',
          name: 'admin-categories',
          component: () => import('@/views/admin/CategoriesView.vue'),
          meta: { title: '分类管理' },
        },
        {
          path: 'data',
          name: 'admin-data',
          component: () => import('@/views/admin/DataView.vue'),
          meta: { title: '数据管理' },
        },
        {
          path: 'audit',
          name: 'admin-audit',
          component: () => import('@/views/admin/AuditView.vue'),
          meta: { title: '审计日志' },
        },
        {
          path: 'settings',
          name: 'admin-settings',
          component: () => import('@/views/admin/SettingsView.vue'),
          meta: { title: '系统设置' },
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
  scrollBehavior(_to, _from, savedPosition) {
    return savedPosition ?? { top: 0 }
  },
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth && !getToken()) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  // 已登录时不再展示登录页，避免重复输入
  if (to.name === 'login' && getToken()) {
    return { path: '/admin/dashboard' }
  }
  return true
})

setUnauthorizedHandler(() => {
  if (router.currentRoute.value.name !== 'login') {
    router.push({ name: 'login', query: { redirect: router.currentRoute.value.fullPath } })
  }
})

router.afterEach((to) => {
  const base = siteSetting.value.site_name || '企业站点导航'
  document.title = to.meta.title && to.meta.title !== '导航' ? `${to.meta.title} · ${base}` : base
})

export default router
