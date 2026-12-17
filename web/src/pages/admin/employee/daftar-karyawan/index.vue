<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { api } from '@/lib/api'
import { downloadFile } from '@/lib/download'
import { formatDateShort } from '@/lib/format'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import { useWorkBaseStore } from '@/stores/workBase'
import PlacementBoard from './components/PlacementBoard.vue'

const route = useRoute()
const router = useRouter()
const workBase = useWorkBaseStore()
const { canCreate, canUpdate, canDelete, canView } = usePermission()
const toast = useToast()

const PLACEMENT = 'placement'
const ready = ref(false)
const rows = ref([])
const meta = ref({ page: 1, per_page: 20, total: 0, last_page: 1 })
const loading = ref(false)
const error = ref('')
const stats = ref({ total: 0, active: 0, inactive: 0, permanent: 0, contract: 0 })
const options = ref({ departments: [], positions: [], references: {} })
const filters = reactive({
  search: '', department_id: '', is_active: '1', page: 1, per_page: 20, sort: 'name', direction: 'asc',
})
const confirm = reactive({ open: false, row: null, saving: false })

const columns = [
  { key: 'code', label: 'Kode', width: 132 },
  { key: 'name', label: 'Nama' },
  { key: 'department', label: 'Bagian', width: 160 },
  { key: 'position', label: 'Jabatan', width: 160 },
  { key: 'employment', label: 'Kepegawaian', width: 132, sortable: false },
  { key: 'contract', label: 'Kontrak', width: 150, sortable: false },
  { key: 'status', label: 'Status', width: 100, align: 'center' },
  { key: 'actions', label: '', width: 108, align: 'center', sortable: false },
]

const tabs = computed(() => [
  ...workBase.activeItems.map((base) => ({
    key: base.code,
    label: `${base.code} · ${base.name}`,
    icon: 'bx-map-pin',
  })),
  { key: PLACEMENT, label: 'Penempatan', icon: 'bx-move' },
])

const activeKey = computed(() => {
  const raw = route.query.tab
  const value = Array.isArray(raw) ? raw[0] : raw
  if (value && tabs.value.some((tab) => tab.key === value)) return value
  return tabs.value[0]?.key ?? ''
})

const isPlacement = computed(() => activeKey.value === PLACEMENT)
const activeBase = computed(() => workBase.findByCode(activeKey.value))

const referenceLabel = (group, code) => {
  if (!code) return ''
  const item = (options.value.references?.[group] ?? []).find((entry) => entry.code === code)
  return item?.label ?? code
}

const contractBadge = (contract) => {
  if (!contract) return null
  const map = {
    active: { label: 'Berlaku', variant: 'success' },
    expiring_soon: { label: 'Segera berakhir', variant: 'warning' },
    expired: { label: 'Berakhir', variant: 'danger' },
    terminated: { label: 'Dihentikan', variant: 'neutral' },
    draft: { label: 'Draft', variant: 'info' },
  }
  return map[contract.status] ?? { label: contract.status, variant: 'neutral' }
}

async function loadOptions() {
  try {
    options.value = await api.get('/core/employees/form-options')
  } catch {
    options.value = { departments: [], positions: [], references: {} }
  }
}

async function loadList() {
  if (!activeBase.value) return
  loading.value = true
  error.value = ''
  try {
    const query = new URLSearchParams({
      work_base_id: String(activeBase.value.id),
      page: String(filters.page),
      per_page: String(filters.per_page),
      sort: filters.sort,
      direction: filters.direction,
      is_active: filters.is_active,
    })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    if (filters.department_id) query.set('department_id', filters.department_id)
    const result = await api.page(`/core/employees?${query.toString()}`)
    rows.value = result.data ?? []
    meta.value = result.meta ?? meta.value
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat daftar karyawan.'
    rows.value = []
  } finally {
    loading.value = false
  }
}

async function loadStats() {
  if (!activeBase.value) return
  try {
    const query = new URLSearchParams({ work_base_id: String(activeBase.value.id) })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    if (filters.department_id) query.set('department_id', filters.department_id)
    stats.value = await api.get(`/core/employees/stats?${query.toString()}`)
  } catch {
    stats.value = { total: 0, active: 0, inactive: 0, permanent: 0, contract: 0 }
  }
}

function reload() {
  if (isPlacement.value) return
  loadList()
  loadStats()
}

let searchTimer
watch(
  () => filters.search,
  () => {
    clearTimeout(searchTimer)
    searchTimer = setTimeout(() => {
      filters.page = 1
      reload()
    }, 300)
  },
)
watch([() => filters.department_id, () => filters.is_active], () => {
  filters.page = 1
  reload()
})
watch(activeKey, () => {
  filters.page = 1
  if (!isPlacement.value) reload()
})

function goPage(page) {
  if (page < 1 || page > meta.value.last_page || page === filters.page) return
  filters.page = page
  loadList()
}

function onSort({ key, direction }) {
  filters.sort = key
  filters.direction = direction
  filters.page = 1
  loadList()
}

function onPerPage(perPage) {
  filters.per_page = perPage
  filters.page = 1
  loadList()
}

function openDetail(row) {
  router.push(`/admin/employee/daftar-karyawan/detail/${row.id}`)
}

function askArchive(row) {
  confirm.row = row
  confirm.open = true
}

async function archive() {
  if (!confirm.row) return
  confirm.saving = true
  try {
    await api.delete(`/core/employees/${confirm.row.id}`)
    toast.success('Karyawan diarsipkan.')
    confirm.open = false
    await loadList()
    await loadStats()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal mengarsipkan karyawan.')
  } finally {
    confirm.saving = false
  }
}

async function exportRows() {
  if (!activeBase.value) return
  try {
    const query = new URLSearchParams({ work_base_id: String(activeBase.value.id) })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    if (filters.department_id) query.set('department_id', filters.department_id)
    await downloadFile(`/core/employees/export?${query.toString()}`, 'karyawan.csv')
  } catch (cause) {
    toast.error(cause?.message || 'Gagal mengekspor karyawan.')
  }
}

onMounted(async () => {
  await Promise.all([workBase.fetch().catch(() => []), loadOptions()])
  ready.value = true
  const raw = route.query.tab
  const value = Array.isArray(raw) ? raw[0] : raw
  if (!value || !tabs.value.some((tab) => tab.key === value)) {
    await router.replace({ query: { ...route.query, tab: tabs.value[0]?.key ?? '' } })
  }
  reload()
})
</script>

<template>
  <div class="ui-page">
    <UiTabs :tabs="tabs" query="tab" variant="strip" aria-label="Work base dan penempatan" />

    <UiPageHeader title="Daftar Karyawan" subtitle="Karyawan per work base, penempatan awal, profil, keluarga, dan dokumen.">
      <template #actions>
        <UiActionButton
          v-if="canCreate('employee.import')"
          resource="employee.import"
          action="create"
          icon="bx-upload"
          label="Impor"
          variant="secondary"
          size="sm"
          @click="router.push('/admin/employee/daftar-karyawan/import')"
        />
        <UiActionButton
          v-if="canView('employee.export') && !isPlacement"
          resource="employee.export"
          action="view"
          icon="bx-download"
          label="Ekspor"
          variant="secondary"
          size="sm"
          @click="exportRows"
        />
        <UiActionButton
          v-if="canCreate('employee')"
          resource="employee"
          action="create"
          icon="bx-plus"
          label="Tambah karyawan"
          size="sm"
          @click="router.push('/admin/employee/daftar-karyawan/tambah')"
        />
      </template>
    </UiPageHeader>

    <PlacementBoard v-if="isPlacement" :work-bases="workBase.activeItems" />

    <template v-else>
      <UiAlert v-if="error" variant="danger" title="Gagal memuat karyawan">
        <div class="dom-inline">
          <span>{{ error }}</span>
          <UiButton variant="secondary" size="sm" @click="loadList">Coba lagi</UiButton>
        </div>
      </UiAlert>

      <div class="dom-stat-grid">
        <UiStatCard label="Total" :value="stats.total" sub="karyawan di work base ini" icon="bx-group" hint=" " />
        <UiStatCard label="Aktif" :value="stats.active" sub="hubungan kerja berjalan" icon="bx-user-check" accent="success" hint=" " />
        <UiStatCard label="Kontrak" :value="stats.contract" sub="status kepegawaian kontrak" icon="bx-file" accent="warning" hint=" " />
        <UiStatCard label="Tetap" :value="stats.permanent" sub="status kepegawaian tetap" icon="bx-badge-check" accent="info" hint=" " />
      </div>

      <UiCard flush>
        <div class="ui-table-toolbar">
          <input v-model="filters.search" class="ui-control ui-table-search" type="search" placeholder="Cari nama, kode, NIP, NIK…" aria-label="Cari karyawan" />
          <select v-model="filters.department_id" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Filter bagian">
            <option value="">Semua bagian</option>
            <option v-for="department in options.departments" :key="department.id" :value="department.id">{{ department.name }}</option>
          </select>
          <select v-model="filters.is_active" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Filter status">
            <option value="1">Aktif</option>
            <option value="0">Nonaktif</option>
            <option value="">Semua status</option>
          </select>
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
          @row-click="openDetail"
          @sort="onSort"
          @update:page="goPage"
          @update:perPage="onPerPage"
        >
          <template #cell:code="{ row }"><span class="dom-code">{{ row.employee_code }}</span></template>
          <template #cell:name="{ row }">
            <span class="ui-cell-strong">{{ row.name }}</span>
            <span class="ui-cell-sub">{{ [row.nip ? `NIP ${row.nip}` : null, row.nik].filter(Boolean).join(' · ') || '—' }}</span>
          </template>
          <template #cell:department="{ row }">{{ row.placement?.department_name || '—' }}</template>
          <template #cell:position="{ row }">{{ row.placement?.position_name || '—' }}</template>
          <template #cell:employment="{ row }">
            <UiBadge :variant="row.employment_status === 'permanent' ? 'success' : row.employment_status === 'contract' ? 'warning' : 'neutral'">
              {{ referenceLabel('employment_status', row.employment_status) || '—' }}
            </UiBadge>
          </template>
          <template #cell:contract="{ row }">
            <template v-if="row.contract">
              <UiBadge :variant="contractBadge(row.contract)?.variant">{{ referenceLabel('contract_type', row.contract.contract_type) || row.contract.contract_type }}</UiBadge>
              <span class="ui-cell-sub">{{ row.contract.end_date ? formatDateShort(row.contract.end_date) : 'Tanpa akhir' }} · {{ contractBadge(row.contract)?.label }}</span>
            </template>
            <span v-else class="ui-text-xs">Belum ada kontrak</span>
          </template>
          <template #cell:status="{ row }"><UiStatusBadge :active="row.is_active" /></template>
          <template #cell:actions="{ row }">
            <div class="dom-row-actions" @click.stop>
              <UiActionButton
                v-if="canUpdate('employee')"
                resource="employee"
                action="update"
                icon="bx-edit"
                icon-only
                size="sm"
                variant="ghost"
                title="Ubah karyawan"
                @click="router.push(`/admin/employee/daftar-karyawan/${row.id}/ubah`)"
              />
              <UiActionButton
                v-if="canDelete('employee')"
                resource="employee"
                action="delete"
                icon="bx-archive"
                icon-only
                size="sm"
                variant="ghost"
                title="Arsipkan karyawan"
                @click="askArchive(row)"
              />
            </div>
          </template>
        </UiDataTable>
      </UiCard>
    </template>

    <UiConfirmDialog
      :open="confirm.open"
      title="Arsipkan karyawan?"
      :message="confirm.row ? `${confirm.row.name} akan diarsipkan. Karyawan dengan kontrak, penggajian, atau terminasi tidak dapat diarsipkan; nonaktifkan saja.` : ''"
      confirm-label="Ya, arsipkan"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="archive"
    />
  </div>
</template>
