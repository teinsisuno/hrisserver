import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { api } from '@/lib/api'

const BIT_KEY = { view: 'v', create: 'c', update: 'u', delete: 'd' }

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const loaded = ref(false)
  const loading = ref(false)

  const isAuthenticated = computed(() => user.value !== null)
  const roles = computed(() => user.value?.roles ?? [])
  const roleLabel = computed(() => roles.value[0]?.name ?? '')
  const engineAccess = computed(() => user.value?.engine_access ?? [])
  const permissions = computed(
    () => user.value?.permissions ?? { core: {}, supervisor: {} },
  )

  const userInitials = computed(() => {
    const name = user.value?.name ?? ''
    return name
      .trim()
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => part.charAt(0).toUpperCase())
      .join('')
  })

  /**
   * can('employee', 'create', 'core')
   * Bit mengikuti matriks V/C/U/D; engine menentukan matriks mana yang dipakai.
   * Kunci '*' adalah wildcard untuk role dengan all_permissions (superadmin),
   * supaya modul baru tidak diam-diam kehilangan akses.
   */
  function can(resource, bit = 'view', engine = 'core') {
    if (!resource) return true
    const matrix = permissions.value?.[engine] ?? {}
    const entry = matrix[resource] ?? matrix['*']
    if (!entry) return false
    return Boolean(entry[BIT_KEY[bit] ?? bit])
  }

  const homePath = computed(() => {
    if (engineAccess.value.includes('core')) return '/admin/dashboard'
    if (engineAccess.value.includes('supervisor')) return '/supervisor/dashboard'
    return '/login'
  })

  async function fetchMe() {
    loading.value = true
    try {
      user.value = await api.get('/auth/me')
    } catch (error) {
      if (error.status !== 401) throw error
      user.value = null
    } finally {
      loaded.value = true
      loading.value = false
    }
    return user.value
  }

  async function login(email, password) {
    user.value = await api.post('/auth/login', { email, password })
    loaded.value = true
    return user.value
  }

  async function logout() {
    try {
      await api.post('/auth/logout')
    } catch {
      // Sesi mungkin sudah tidak berlaku; tetap bersihkan state lokal.
    }
    user.value = null
  }

  return {
    user,
    loaded,
    loading,
    isAuthenticated,
    roles,
    roleLabel,
    engineAccess,
    permissions,
    userInitials,
    can,
    homePath,
    fetchMe,
    login,
    logout,
  }
})
