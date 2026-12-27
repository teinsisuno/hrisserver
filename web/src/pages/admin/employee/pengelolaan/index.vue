<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { api } from '@/lib/api'
import { formatDateShort } from '@/lib/format'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import { useWorkBaseStore } from '@/stores/workBase'
import ModalPengakhiran from './components/ModalPengakhiran.vue'
import ModalRekrutUlang from './components/ModalRekrutUlang.vue'

const route = useRoute()
const router = useRouter()
const workBase = useWorkBaseStore()
const { canCreate, canView } = usePermission()
const toast = useToast()

const AKSI_PENGAKHIRAN = [
  { key: 'resign', label: 'Resign', type: 'resign', icon: 'bx-log-out' },
  { key: 'fired', label: 'PHK', type: 'fired', icon: 'bx-user-x' },
  { key: 'retirement', label: 'Pensiun', type: 'retirement', icon: 'bx-time-five' },
  { key: 'contract_end', label: 'Habis Kontrak', type: 'contract_end', icon: 'bx-calendar-x' },
  { key: 'death', label: 'Meninggal', type: 'death', icon: 'bx-plus-medical' },
]

const loading = ref(false)
const error = ref('')
const rows = ref([])
const meta = ref({ page: 1, per_page: 20, total: 0, last_page: 1 })
const options = ref({ work_bases: [], departments: [], positions: [], salary_grades: [], references: {} })
const filters = reactive({ search: '', page: 1, per_page: 20, sort: 'name', direction: 'asc' })
const openMenuId = ref(null)

const termination = reactive({ open: false, employee: null, type: '' })
const rehire = reactive({ open: false, employee: null })

const tabs = computed(() =>
  workBase.activeItems.map((item) => ({
    key: item.code,
    label: `${item.code} · ${item.name}`,
    icon: 'bx-map-pin',
  })),
)

const activeKey = computed(() => {
  const raw = route.query.tab
  const value = Array.isArray(raw) ? raw[0] : raw
  if (value && tabs.value.some((tab) => tab.key === value)) return value
  return tabs.value[0]?.key ?? ''
})
const activeBase = computed(() => workBase.findByCode(activeKey.value))
const subtitle = computed(() => (activeBase.value
  ? `Daftar karyawan ${activeBase.value.code} — ${activeBase.value.name}. Klik baris untuk membuka profil, riwayat pekerjaan, gaji, kontrak, dan kompensasinya.`
  : 'Daftar karyawan per work base beserta status kepegawaian dan kontraknya.'))

const columns = [
  { key: 'employee_code', label: 'Kode', width: 130 },
  { key: 'name', label: 'Nama' },
  { key: 'employment_status_label', label: 'Status Kepegawaian', width: 160 },
  { key: 'resign_status', label: 'Status Keluar', width: 150, sortable: false },
  { key: 'contract_status', label: 'Status Kontrak', width: 200, sortable: false },
  { key: 'actions', label: 'Aksi', width: 128, align: 'center', sortable: false },
]

function refEntry(group, code) {
  return (options.value.references?.[group] ?? []).find((item) => item.code === code)
}

function referenceLabel(group, code) {
  if (!code) return ''
  return refEntry(group, code)?.label ?? code
}

function referenceColor(group, code, fallback = 'neutral') {
  return refEntry(group, code)?.color || fallback
}

async function loadOptions() {
  try {
    options.value = await api.get('/core/employees/form-options')
  } catch {
    options.value = { work_bases: [], departments: [], positions: [], salary_grades: [], references: {} }
  }
}

async function loadList() {
  if (!activeBase.value) {
    rows.value = []
    meta.value = { page: 1, per_page: filters.per_page, total: 0, last_page: 1 }
    return
  }
  loading.value = true
  error.value = ''
  try {
    const query = new URLSearchParams({
      work_base_id: String(activeBase.value.id),
      page: String(filters.page),
      per_page: String(filters.per_page),
      sort: filters.sort,
      direction: filters.direction,
    })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    const result = await api.page(`/core/employees/management?${query.toString()}`)
    rows.value = result.data ?? []
    meta.value = result.meta ?? { page: 1, per_page: filters.per_page, total: rows.value.length, last_page: 1 }
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat daftar karyawan.'
    rows.value = []
  } finally {
    loading.value = false
  }
}

let searchTimer
watch(() => filters.search, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    filters.page = 1
    loadList()
  }, 300)
})

watch(activeKey, () => {
  filters.search = ''
  filters.page = 1
  loadList()
})

function onSort({ key, direction }) {
  filters.sort = key
  filters.direction = direction
  filters.page = 1
  loadList()
}

function goPage(page) {
  if (page < 1 || page > meta.value.last_page || page === filters.page) return
  filters.page = page
  loadList()
}

function onPerPage(perPage) {
  filters.per_page = perPage
  filters.page = 1
  loadList()
}

function openProfile(row) {
  if (!canView('employee')) return
  router.push(`/admin/employee/daftar-karyawan/detail/${row.id}?tab=riwayat`)
}

function toggleMenu(row) {
  openMenuId.value = openMenuId.value === row.id ? null : row.id
}

function closeMenu() {
  openMenuId.value = null
}

function openTermination(row, aksi) {
  openMenuId.value = null
  termination.employee = row
  termination.type = aksi.type
  termination.open = true
}

function closeTermination() {
  termination.open = false
  termination.employee = null
  termination.type = ''
}

async function onTerminationSuccess() {
  closeTermination()
  await loadList()
}

function openRehire(row) {
  rehire.employee = row
  rehire.open = true
}

function closeRehire() {
  rehire.open = false
  rehire.employee = null
}

async function onRehireSuccess() {
  closeRehire()
  await loadList()
}

function statusClass(row) {
  if (row.employment_status) {
    return { label: row.employment_status_label || referenceLabel('employment_status', row.employment_status), variant: row.employment_status_warna || referenceColor('employment_status', row.employment_status) }
  }
  if (row.termination) {
    return { label: row.termination.termination_type_label || row.termination.termination_type, variant: row.termination.termination_type_warna || 'danger' }
  }
  return null
}

function contractLine(row) {
  if (row.contract) {
    return {
      typeLabel: row.contract_type_label || referenceLabel('contract_type', row.contract_type) || referenceLabel('contract_type', row.contract.contract_type),
      typeVariant: row.contract_type_warna || referenceColor('contract_type', row.contract_type),
      statusLabel: row.contract.status_label || row.contract.status,
      statusVariant: row.contract.status_warna || 'neutral',
      hasContract: true,
      hasType: true,
    }
  }
  const typeLabel = row.contract_type_label || referenceLabel('contract_type', row.contract_type)
  if (typeLabel) {
    return { typeLabel, typeVariant: row.contract_type_warna || referenceColor('contract_type', row.contract_type), statusLabel: 'Belum ada berkas', statusVariant: 'warning', hasContract: false, hasType: true }
  }
  return { typeLabel: '', typeVariant: 'neutral', statusLabel: 'Belum diunggah', statusVariant: 'neutral', hasContract: false, hasType: false }
}

onMounted(async () => {
  document.addEventListener('click', closeMenu)
  await Promise.all([workBase.fetch().catch(() => []), loadOptions()])
  const raw = route.query.tab
  const value = Array.isArray(raw) ? raw[0] : raw
  if (!value || !tabs.value.some((tab) => tab.key === value)) {
    await router.replace({ query: { ...route.query, tab: tabs.value[0]?.key ?? '' } })
  }
  await loadList()
})

onBeforeUnmount(() => {
  document.removeEventListener('click', closeMenu)
  clearTimeout(searchTimer)
})
</script>

<template>
  <div class="ui-page" @click="closeMenu">
    <UiTabs :tabs="tabs" query="tab" variant="strip" aria-label="Pilih work base" />

    <UiPageHeader title="Pengelolaan Karyawan" :subtitle="subtitle" />

    <UiAlert v-if="error" variant="danger" title="Gagal memuat karyawan">
      <div class="dom-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="loadList">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <UiCard flush>
      <div class="ui-table-toolbar">
        <input
          v-model="filters.search"
          class="ui-control ui-table-search"
          type="search"
          placeholder="Cari nama, kode, NIP, atau NIK…"
          aria-label="Cari karyawan"
        />
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ meta.total }} karyawan</span>
      </div>

      <UiDataTable
        :columns="columns"
        :rows="rows"
        :loading="loading"
        empty-text="Belum ada karyawan di work base ini."
        server-sort
        :sort-key="filters.sort"
        :sort-direction="filters.direction"
        :page="meta.page"
        :per-page="meta.per_page"
        :total="meta.total"
        @row-click="openProfile"
        @sort="onSort"
        @update:page="goPage"
        @update:perPage="onPerPage"
      >
        <template #cell:employee_code="{ row }">
          <span class="dom-code">{{ row.employee_code || '—' }}</span>
        </template>

        <template #cell:name="{ row }">
          <span class="ui-cell-strong">{{ row.name }}</span>
          <span class="ui-cell-sub">
            {{ [row.nip ? `NIP ${row.nip}` : null, row.position].filter(Boolean).join(' · ') || '—' }}
          </span>
        </template>

        <template #cell:employment_status_label="{ row }">
          <UiBadge v-if="statusClass(row)" :variant="statusClass(row).variant">
            {{ statusClass(row).label }}
          </UiBadge>
          <span v-else class="ui-text-xs">—</span>
        </template>

        <template #cell:resign_status="{ row }">
          <div v-if="row.termination" class="dom-status-cell">
            <UiBadge :variant="row.termination.termination_type_warna || 'danger'">
              {{ row.termination.termination_type_label || row.termination.termination_type }}
            </UiBadge>
            <span class="ui-cell-sub">{{ formatDateShort(row.termination.effective_date) }}</span>
          </div>
          <span v-else class="ui-text-xs">Masih aktif</span>
        </template>

        <template #cell:contract_status="{ row }">
          <div class="dom-status-cell">
            <UiBadge v-if="contractLine(row).hasType" :variant="contractLine(row).typeVariant">
              {{ contractLine(row).typeLabel }}
            </UiBadge>
            <UiBadge
              v-if="contractLine(row).hasType || contractLine(row).hasContract"
              :variant="contractLine(row).statusVariant"
              plain
            >
              {{ contractLine(row).statusLabel }}
            </UiBadge>
            <span v-if="!contractLine(row).hasType && !contractLine(row).hasContract" class="ui-text-xs">
              Belum diunggah
            </span>
          </div>
        </template>

        <template #cell:actions="{ row }">
          <div class="dom-row-actions" @click.stop>
            <div v-if="row.is_active && !row.termination && canCreate('employee.termination')" class="ui-pop-anchor">
              <UiActionButton
                resource="employee.termination"
                action="create"
                icon="bx-log-out"
                icon-only
                size="sm"
                variant="ghost"
                title="Pengakhiran masa kerja"
                @click="toggleMenu(row)"
              />
              <div class="ui-pop ui-pop--right ui-pop--w-sm" :class="{ 'is-open': openMenuId === row.id }">
                <div class="ui-menu__label">Pengakhiran</div>
                <button
                  v-for="aksi in AKSI_PENGAKHIRAN"
                  :key="aksi.key"
                  type="button"
                  class="ui-menu__item is-danger"
                  @click="openTermination(row, aksi)"
                >
                  <UiIcon :name="aksi.icon" />
                  {{ aksi.label }}
                </button>
              </div>
            </div>

            <UiActionButton
              v-if="!row.is_active && canCreate('employee.movement') && canCreate('employee.contract') && canView('employee')"
              resource="employee.movement"
              action="create"
              icon="bx-user-plus"
              icon-only
              size="sm"
              variant="ghost"
              title="Rekrut Ulang"
              @click="openRehire(row)"
            />

            <UiButton
              v-if="canView('employee')"
              variant="ghost"
              size="sm"
              icon-only
              title="Buka profil karyawan"
              @click="openProfile(row)"
            >
              <UiIcon name="bx-right-arrow-alt" />
            </UiButton>
          </div>
        </template>
      </UiDataTable>
    </UiCard>

    <ModalPengakhiran
      :open="termination.open"
      :employee="termination.employee"
      :termination-type="termination.type"
      :options="options"
      @close="closeTermination"
      @success="onTerminationSuccess"
    />
    <ModalRekrutUlang
      :open="rehire.open"
      :employee="rehire.employee"
      :options="options"
      @close="closeRehire"
      @success="onRehireSuccess"
    />
  </div>
</template>
