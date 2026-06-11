/**
 * 路由設定（OSS 維修管理後台）
 *
 * 符合規範：
 * - §6.1  每路由 meta.title（→ document.title）；尾端 404 catch-all
 * - §6.2  導航守衛：未認證導向登入、已認證跳過登入、角色守衛
 * - §15.1 路由懶載入：頁面元件一律 () => import()
 */
import { createRouter, createWebHistory } from 'vue-router'
import MainLayout from '@/layouts/MainLayout.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/LoginView.vue'),
      meta: { requiresAuth: false, title: '登入' },
    },
    {
      path: '/change-password',
      name: 'ChangePassword',
      component: () => import('@/views/ChangePasswordView.vue'),
      meta: { requiresAuth: true, title: '變更密碼' },
    },
    {
      path: '/',
      component: MainLayout,
      meta: { requiresAuth: true },
      children: [
        { path: '', name: 'Dashboard', component: () => import('@/views/DashboardView.vue'), meta: { title: '維修進度看板' } },
        { path: 'work-orders', name: 'WorkOrders', component: () => import('@/views/WorkOrderListView.vue'), meta: { title: '工單管理', permission: 'jobs:read' } },
        { path: 'acceptance', name: 'Acceptance', component: () => import('@/views/AcceptanceView.vue'), meta: { title: '驗收簽核', permission: 'jobs:write' } },
        { path: 'settlement', name: 'Settlement', component: () => import('@/views/SettlementView.vue'), meta: { title: '結算', permission: 'jobs:write' } },
        { path: 'assign-rules', name: 'AssignRules', component: () => import('@/views/AssignRulesView.vue'), meta: { title: '派案規則', roles: ['admin'], permission: 'masters:write' } },
        { path: 'masters', name: 'Masters', component: () => import('@/views/MastersView.vue'), meta: { title: '廠商 / 費用主檔', permission: 'masters:read' } },
      ],
    },
    { path: '/:pathMatch(.*)*', name: 'NotFound', redirect: '/', meta: { title: '頁面不存在' } },
  ],
})

// ── §6.2 導航守衛 ───────────────────────────────────────────────
let authInitialized = false

router.beforeEach(async (to) => {
  const { useAuthStore } = await import('@/stores')
  const authStore = useAuthStore()

  if (!authInitialized) {
    authInitialized = true
    await authStore.initAuth()
  }

  const pageTitle = (to.meta as Record<string, unknown>).title as string | undefined
  document.title = pageTitle ? `${pageTitle}｜OSS 維修管理後台` : 'OSS 維修管理後台'

  const requiresAuth = to.matched.some((r) => r.meta.requiresAuth !== false)

  if (requiresAuth && !authStore.isAuthenticated) return { name: 'Login' }
  if (to.name === 'Login' && authStore.isAuthenticated) return { path: '/' }

  if (authStore.isAuthenticated && authStore.passwordChangeRequired && to.name !== 'ChangePassword' && to.name !== 'Login') {
    return { name: 'ChangePassword', query: { reason: 'expired' } }
  }

  if (requiresAuth && authStore.isAuthenticated) {
    const meta = to.meta as Record<string, unknown>
    const requiredRoles = meta.roles as string[] | undefined
    if (requiredRoles && requiredRoles.length && !authStore.hasRole(requiredRoles)) return { path: '/' }
    // §F6：依後端 RBAC 權限把關頁面（與後端 masters:* / jobs:* 對齊），避免進入後 API 全 403 的死頁
    const requiredPerm = meta.permission as string | string[] | undefined
    if (requiredPerm && !authStore.hasPermission(requiredPerm)) return { path: '/' }
  }
})

export default router
