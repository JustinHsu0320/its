/**
 * 路由設定（OSS 技師端 App）
 * §6.1 每路由 meta.title；§6.2 導航守衛；§15.1 懶載入。
 * Tab 三頁（首頁/工單/我的）共用 TabShell；詳情/派工/回報/廠商為全螢幕推送頁。
 */
import { createRouter, createWebHistory } from 'vue-router'
import TabShell from '@/layouts/TabShell.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/login', name: 'Login', component: () => import('@/views/LoginView.vue'), meta: { requiresAuth: false, title: '登入' } },
    {
      path: '/', component: TabShell, meta: { requiresAuth: true },
      children: [
        { path: '', name: 'Home', component: () => import('@/views/HomeView.vue'), meta: { title: '首頁' } },
        { path: 'jobs', name: 'JobList', component: () => import('@/views/JobListView.vue'), meta: { title: '我的工單' } },
        { path: 'profile', name: 'Profile', component: () => import('@/views/ProfileView.vue'), meta: { title: '我的' } },
      ],
    },
    { path: '/jobs/:id', name: 'JobDetail', component: () => import('@/views/JobDetailView.vue'), meta: { requiresAuth: true, title: '工單詳情' } },
    { path: '/jobs/:id/dispatch', name: 'Dispatch', component: () => import('@/views/DispatchView.vue'), meta: { requiresAuth: true, title: '派工詳情' } },
    { path: '/jobs/:id/report', name: 'Report', component: () => import('@/views/ReportView.vue'), meta: { requiresAuth: true, title: '完工回報' } },
    { path: '/maker', name: 'Maker', component: () => import('@/views/MakerView.vue'), meta: { requiresAuth: true, title: '廠商資訊' } },
    { path: '/change-password', name: 'ChangePassword', component: () => import('@/views/ChangePasswordView.vue'), meta: { requiresAuth: true, title: '變更密碼' } },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

let authInitialized = false
router.beforeEach(async (to) => {
  const { useAuthStore } = await import('@/stores')
  const authStore = useAuthStore()
  if (!authInitialized) { authInitialized = true; await authStore.initAuth() }

  const title = (to.meta as Record<string, unknown>).title as string | undefined
  document.title = title ? `${title}｜OSS 技師端` : 'OSS 技師端'

  const requiresAuth = to.matched.some((r) => r.meta.requiresAuth !== false)
  if (requiresAuth && !authStore.isAuthenticated) return { name: 'Login' }
  if (to.name === 'Login' && authStore.isAuthenticated) return { path: '/' }
  // 強制改密：未完成前只放行 ChangePassword（後端對其餘 API 一律 403）。
  if (authStore.isAuthenticated && authStore.passwordChangeRequired && to.name !== 'ChangePassword' && to.name !== 'Login') {
    return { name: 'ChangePassword' }
  }
})

export default router
