<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import { useAuthStore } from '@/stores/auth'
import { useEngineStore } from '@/stores/engine'
import SidebarItem from './SidebarItem.vue'

const auth = useAuthStore()
const engine = useEngineStore()
const route = useRoute()

// Menu induk yang sedang terbuka. Disimpan agar tidak menutup sendiri saat
// halaman dimuat ulang; induk dari halaman aktif selalu dibuka otomatis.
const STORAGE_KEY = 'hris:nav:open'

function readOpen() {
  try {
    const raw = JSON.parse(window.localStorage.getItem(STORAGE_KEY) ?? '[]')
    return Array.isArray(raw) ? raw.filter((key) => typeof key === 'string') : []
  } catch {
    return []
  }
}

const openKeys = ref(readOpen())

function persist() {
  window.localStorage.setItem(STORAGE_KEY, JSON.stringify(openKeys.value))
}

// Menu tumbuh per fase. Item tanpa halaman tidak ditambahkan agar tidak ada
// tautan mati; setiap item disaring dengan izin V pada resource-nya, dan induk
// hanya tampil bila punya minimal satu anak yang boleh dilihat.
const definitions = [
  { title: 'Dashboard', icon: 'bx-grid-alt', to: '/admin/dashboard', resource: 'dashboard' },
  {
    title: 'Data Master',
    icon: 'bx-data',
    key: 'data-master',
    children: [
      {
        title: 'Work Base',
        icon: 'bx-building-house',
        to: '/admin/organization/work-base',
        resource: 'work_base',
      },
      {
        title: 'Titik Absen',
        icon: 'bx-map',
        to: '/admin/organization/titik-absen',
        resource: 'work_base.point',
      },
      {
        title: 'Bagian',
        icon: 'bx-sitemap',
        to: '/admin/organization/bagian',
        resource: 'department',
      },
      {
        title: 'Jabatan',
        icon: 'bx-id-card',
        to: '/admin/organization/jabatan',
        resource: 'position',
      },
      {
        title: 'Golongan Gaji',
        icon: 'bx-layer',
        to: '/admin/organization/golongan-gaji',
        resource: 'salary_grade',
      },
      {
        title: 'Kalender & Libur',
        icon: 'bx-calendar',
        to: '/admin/schedule/kalender',
        resource: 'schedule.calendar',
      },
      {
        title: 'Referensi',
        icon: 'bx-list-ul',
        to: '/admin/master/referensi',
        resource: 'reference',
      },
    ],
  },
  {
    title: 'Karyawan',
    icon: 'bx-group',
    key: 'karyawan',
    children: [
      {
        title: 'Daftar Karyawan',
        icon: 'bx-user',
        to: '/admin/employee/daftar-karyawan',
        resource: 'employee',
      },
      {
        title: 'Pengelolaan Karyawan',
        icon: 'bx-transfer-alt',
        to: '/admin/employee/pengelolaan',
        resource: 'employee.movement',
      },
    ],
  },
  {
    title: 'Pengaturan',
    icon: 'bx-cog',
    key: 'pengaturan',
    children: [
      { title: 'Pengguna', icon: 'bx-user', to: '/admin/platform/pengguna', resource: 'user' },
      { title: 'Role & Izin', icon: 'bx-lock-alt', to: '/admin/platform/role', resource: 'role' },
      {
        title: 'Profil Cabang',
        icon: 'bx-buildings',
        to: '/admin/setting/profil-cabang',
        resource: 'branch.profile',
      },
      {
        title: 'Identitas Instalasi',
        icon: 'bx-server',
        to: '/admin/setting/instalasi',
        resource: 'instance',
      },
    ],
  },
]

function canSee(item) {
  if (item.children?.length) return item.children.some(canSee)
  return !item.resource || auth.can(item.resource, 'view', 'core')
}

function filterTree(item) {
  const children = item.children?.map(filterTree).filter(Boolean)
  if (children) return children.length ? { ...item, children } : null
  return canSee(item) ? item : null
}

const menu = computed(() => definitions.map(filterTree).filter(Boolean))

function isOpen(key) {
  return openKeys.value.includes(key)
}

function toggle(key) {
  if (!key) return
  // Saat sidebar diciutkan teks menu tersembunyi. Klik induk berarti "buka
  // sidebar lalu tampilkan anaknya", bukan menutup grup yang tak terlihat.
  if (engine.sidebarCollapsed) {
    engine.toggleSidebar()
    if (!isOpen(key)) {
      openKeys.value = [...openKeys.value, key]
      persist()
    }
    return
  }
  openKeys.value = isOpen(key)
    ? openKeys.value.filter((item) => item !== key)
    : [...openKeys.value, key]
  persist()
}

function isPathActive(to) {
  return Boolean(to) && (route.path === to || route.path.startsWith(`${to}/`))
}

function containsActive(item) {
  if (item.to) return isPathActive(item.to)
  return (item.children ?? []).some(containsActive)
}

// Buka otomatis seluruh induk dari halaman yang sedang dibuka.
function openAncestors(items) {
  let changed = false
  for (const item of items) {
    if (!item.children) continue
    if (!item.children.some(containsActive)) continue
    if (!isOpen(item.key)) {
      openKeys.value.push(item.key)
      changed = true
    }
    if (openAncestors(item.children)) changed = true
  }
  return changed
}

watch(
  () => route.path,
  () => {
    if (openAncestors(menu.value)) persist()
  },
  { immediate: true },
)
</script>

<template>
  <aside class="ui-shell__side">
    <div class="ui-shell__brand">
      <span class="ui-shell__brand-mark">H</span>
      <span class="ui-shell__brand-name">HRIS</span>
    </div>
    <nav class="ui-nav" aria-label="Menu utama">
      <SidebarItem
        v-for="item in menu"
        :key="item.to || item.key"
        :item="item"
        :open-keys="openKeys"
        @toggle="toggle"
      />
    </nav>
  </aside>
</template>
