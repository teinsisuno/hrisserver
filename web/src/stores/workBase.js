import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { api } from '@/lib/api'

// Daftar work base yang boleh diakses akun. Dipakai pita tab di halaman
// karyawan, kontrak, kompensasi, dan gaji.
export const useWorkBaseStore = defineStore('workBase', () => {
  const items = ref([])
  const scopeAll = ref(false)
  const loaded = ref(false)
  const loading = ref(false)

  const activeItems = computed(() => items.value)

  async function fetch(force = false) {
    if (loaded.value && !force) return items.value
    loading.value = true
    try {
      const payload = await api.get('/core/work-bases')
      items.value = payload?.items ?? []
      scopeAll.value = Boolean(payload?.scope_all)
      loaded.value = true
      return items.value
    } finally {
      loading.value = false
    }
  }

  function findByCode(code) {
    if (!code) return null
    return items.value.find((item) => item.code === code) ?? null
  }

  function findById(id) {
    if (!id) return null
    return items.value.find((item) => item.id === Number(id)) ?? null
  }

  return { items, scopeAll, loaded, loading, activeItems, fetch, findByCode, findById }
})
