<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import WorkBaseFormModal from '../components/WorkBaseFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const rows = ref([])
const meta = ref({ page: 1, per_page: 20, total: 0, last_page: 1 })
const loading = ref(true)
const error = ref('')
const filters = reactive({ search: '', status: '', page: 1, per_page: 20 })

const form = reactive({ open: false, item: null, saving: false, errors: {} })
const confirm = reactive({ open: false, row: null, saving: false })

const columns = [
  { key: 'code', label: 'Kode', width: 130 },
  { key: 'name', label: 'Work base' },
  { key: 'type', label: 'Tipe', width: 120 },
  { key: 'timezone', label: 'Zona waktu', width: 130 },
  { key: 'status', label: 'Status', width: 110, align: 'center' },
  { key: 'actions', label: '', width: 118, align: 'center' },
]

const typeLabels = {
  plant: 'Pabrik',
  office: 'Kantor',
  warehouse: 'Gudang',
  client: 'Lokasi klien',
  other: 'Lainnya',
}

const from = computed(() => (meta.value.total === 0 ? 0 : (meta.value.page - 1) * meta.value.per_page + 1))
const to = computed(() => Math.min(meta.value.page * meta.value.per_page, meta.value.total))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const query = new URLSearchParams({ page: String(filters.page), per_page: String(filters.per_page) })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    if (filters.status) query.set('status', filters.status)
    const result = await api.page(`/core/organization/work-bases?${query.toString()}`)
    rows.value = result.data ?? []
    meta.value = result.meta ?? meta.value
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat work base.'
  } finally {
    loading.value = false
  }
}

let searchTimer
watch(
  () => filters.search,
  () => {
    clearTimeout(searchTimer)
    searchTimer = setTimeout(() => {
      filters.page = 1
      load()
    }, 300)
  },
)
watch(
  () => filters.status,
  () => {
    filters.page = 1
    load()
  },
)

function openCreate() {
  form.item = null
  form.errors = {}
  form.open = true
}

function openEdit(row) {
  form.item = row
  form.errors = {}
  form.open = true
}

async function save(payload) {
  form.saving = true
  form.errors = {}
  try {
    if (form.item) {
      await api.put(`/core/organization/work-bases/${form.item.id}`, payload)
      toast.success('Work base diperbarui.')
    } else {
      await api.post('/core/organization/work-bases', payload)
      toast.success('Work base ditambahkan.')
    }
    form.open = false
    await load()
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan work base.')
  } finally {
    form.saving = false
  }
}

async function setPrimary(row) {
  try {
    await api.put(`/core/organization/work-bases/${row.id}`, { is_primary: true })
    toast.success('Work base utama diperbarui.')
    await load()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal mengubah work base utama.')
  }
}

function askDelete(row) {
  confirm.row = row
  confirm.open = true
}

async function doDelete() {
  if (!confirm.row) return
  confirm.saving = true
  try {
    await api.delete(`/core/organization/work-bases/${confirm.row.id}`)
    toast.success('Work base dihapus.')
    confirm.open = false
    if (rows.value.length === 1 && meta.value.page > 1) filters.page -= 1
    await load()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus work base.')
  } finally {
    confirm.saving = false
  }
}

function goPage(page) {
  if (page < 1 || page > meta.value.last_page || page === filters.page) return
  filters.page = page
  load()
}

function onPerPage(perPage) {
  filters.per_page = perPage
  filters.page = 1
  load()
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Work Base" subtitle="Unit pengelolaan di dalam cabang. Work base menjadi batas data pengguna dan titik absen.">
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loading" @click="load">
          <UiIcon name="bx-refresh" />
          <span>Muat ulang</span>
        </UiButton>
        <UiActionButton
          v-if="canCreate('work_base')"
          resource="work_base"
          action="create"
          icon="bx-plus"
          label="Tambah work base"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat work base">
      <div class="dom-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="load">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <UiCard flush>
      <div class="ui-table-toolbar">
        <input
          v-model="filters.search"
          class="ui-control ui-table-search"
          type="search"
          placeholder="Cari kode atau nama…"
          aria-label="Cari work base"
        />
        <select v-model="filters.status" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Status work base">
          <option value="">Semua status</option>
          <option value="active">Aktif</option>
          <option value="inactive">Nonaktif</option>
        </select>
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ meta.total }} work base</span>
      </div>

      <UiDataTable
        :columns="columns"
        :rows="rows"
        :loading="loading"
        empty-text="Belum ada work base."
        :page="meta.page"
        :per-page="meta.per_page"
        :total="meta.total"
        @update:page="goPage"
        @update:perPage="onPerPage"
      >
        <template #cell:code="{ row }">
          <span class="dom-code">{{ row.code }}</span>
          <UiBadge v-if="row.is_primary" variant="primary" class="dom-badge-inline">Utama</UiBadge>
        </template>
        <template #cell:name="{ row }">
          <span class="ui-cell-strong">{{ row.name }}</span>
          <span class="ui-cell-sub">{{ row.employee_count }} karyawan aktif · {{ row.point_count }} titik absen</span>
        </template>
        <template #cell:type="{ row }">{{ typeLabels[row.type] || row.type }}</template>
        <template #cell:timezone="{ row }">{{ row.timezone }}</template>
        <template #cell:status="{ row }">
          <UiStatusBadge :active="row.is_active" />
        </template>
        <template #cell:actions="{ row }">
          <div class="dom-row-actions">
            <UiActionButton
              v-if="canUpdate('work_base') && !row.is_primary && row.is_active"
              resource="work_base"
              action="update"
              icon="bx-star"
              icon-only
              size="sm"
              variant="ghost"
              title="Jadikan work base utama"
              @click="setPrimary(row)"
            />
            <UiActionButton
              v-if="canUpdate('work_base')"
              resource="work_base"
              action="update"
              icon="bx-edit"
              icon-only
              size="sm"
              variant="ghost"
              title="Ubah work base"
              @click="openEdit(row)"
            />
            <UiActionButton
              v-if="canDelete('work_base')"
              resource="work_base"
              action="delete"
              icon="bx-trash"
              icon-only
              size="sm"
              variant="ghost"
              title="Hapus work base"
              @click="askDelete(row)"
            />
          </div>
        </template>
      </UiDataTable>
    </UiCard>

    <WorkBaseFormModal
      :open="form.open"
      :item="form.item"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus work base?"
      :message="confirm.row ? `Work base ${confirm.row.name} akan dihapus. Data yang masih dipakai tidak dapat dihapus.` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>


