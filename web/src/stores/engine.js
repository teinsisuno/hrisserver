import { ref } from 'vue'
import { defineStore } from 'pinia'

const SIDEBAR_KEY = 'hris:sidebar:collapsed'

export const useEngineStore = defineStore('engine', () => {
  const active = ref('core')
  const sidebarCollapsed = ref(localStorage.getItem(SIDEBAR_KEY) === '1')

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
    localStorage.setItem(SIDEBAR_KEY, sidebarCollapsed.value ? '1' : '0')
  }

  // URL adalah otoritas engine; route guard memanggil ini setiap navigasi.
  function syncFromPath(path) {
    active.value = path.startsWith('/supervisor') ? 'supervisor' : 'core'
  }

  return { active, sidebarCollapsed, toggleSidebar, syncFromPath }
})
