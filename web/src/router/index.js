import { createRouter, createWebHistory } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import { useEngineStore } from '@/stores/engine'
import coreRoutes from './core.routes'
import supervisorRoutes from './supervisor.routes'

const routes = [
  { path: '/', redirect: '/login' },
  {
    path: '/login',
    name: 'login',
    component: () => import('@/pages/LoginPage.vue'),
    meta: { guest: true },
  },
  {
    path: '/403',
    name: 'forbidden',
    component: () => import('@/pages/Errors/ForbiddenPage.vue'),
    meta: { requiresAuth: true },
  },
  ...coreRoutes,
  ...supervisorRoutes,
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

// Urutan pemeriksaan mengikuti docs/arsitektur.md §5.3.
router.beforeEach(async (to) => {
  const auth = useAuthStore()

  // Halaman tamu tidak memanggil /auth/me: menghindari 401 yang tidak perlu
  // setiap kali halaman login dibuka. Sesi yang masih hidup tetap dikenali
  // saat pengguna menuju halaman terlindungi.
  if (!auth.loaded && !to.meta.guest) {
    await auth.fetchMe()
  }

  if (to.meta.guest && auth.isAuthenticated) {
    return auth.homePath
  }

  if (to.meta.requiresAuth) {
    if (!auth.isAuthenticated) {
      return { path: '/login', query: { redirect: to.fullPath } }
    }

    const target = to.meta.engine || 'core'
    if (to.meta.engine && !auth.engineAccess.includes(to.meta.engine)) {
      return '/403'
    }
    if (to.meta.resource && !auth.can(to.meta.resource, 'view', target)) {
      return '/403'
    }
  }

  useEngineStore().syncFromPath(to.path)
  return true
})

export default router
