<script setup>
import { computed, onMounted, reactive, ref } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import DepartmentFormModal from '../components/DepartmentFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const rows = ref([])
const loading = ref(true)
const error = ref('')
const filters = reactive({ search: '', status: '' })

const form = reactive({ open: false, item: null, defaultParentId: '', saving: false, errors: {} })
const confirm = reactive({ open: false, row: null, saving: false })

const columns = [
  { key: 'name', label: 'Bagian' },
  { key: 'parent_name', label: 'Induk', width: 170 },
  { key: 'usage', label: 'Dipakai', width: 150 },
  { key: 'status', label: 'Status', width: 110, align: 'center' },
  { key: 'actions', label: '', width: 118, align: 'center' },
]

const filtered = computed(() => {
  const search = filters.search.trim().toLowerCase()
  return rows.value.filter((row) => {
    if (filters.status === 'active' && !row.is_active) return false
    if (filters.status === 'inactive' && row.is_active) return false
    if (!search) return true
    return row.code.toLowerCase().includes(search) || row.name.toLowerCase().includes(search)
  })
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    rows.value = (await api.get('/core/organization/departments')) ?? []
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat bagian.'
  } finally {
    loading.value = false
  }
}

function openCreate(parentId = '') {
  form.item = null
  form.defaultParentId = parentId
  form.errors = {}
  form.open = true
}

function openEdit(row) {
  form.item = row
  form.defaultParentId = ''
  form.errors = {}
  form.open = true
}

async function save(payload) {
  form.saving = true
  form.errors = {}
  try {
    if (form.item) {
      await api.put(`/core/organization/departments/${form.item.id}`, payload)
      toast.success('Bagian diperbarui.')
    } else {
      await api.post('/core/organization/departments', payload)
      toast.success('Bagian ditambahkan.')
    }
    form.open = false
    await load()
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan bagian.')
  } finally {
    form.saving = false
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
    await api.delete(`/core/organization/departments/${confirm.row.id}`)
    toast.success('Bagian dihapus.')
    confirm.open = false
    await load()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus bagian.')
  } finally {
    confirm.saving = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Bagian" subtitle="Struktur bagian berhierarki. Bagian dipakai jabatan dan riwayat penempatan karyawan.">
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loading" @click="load">
          <UiIcon name="bx-refresh" />
          <span>Muat ulang</span>
        </UiButton>
        <UiActionButton
          v-if="canCreate('department')"
          resource="department"
          action="create"
          icon="bx-plus"
          label="Tambah bagian"
          size="sm"
          @click="openCreate()"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat bagian">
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
          placeholder="Cari kode atau nama bagian…"
          aria-label="Cari bagian"
        />
        <select v-model="filters.status" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Status bagian">
          <option value="">Semua status</option>
          <option value="active">Aktif</option>
          <option value="inactive">Nonaktif</option>
        </select>
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ filtered.length }} bagian</span>
      </div>

      <UiDataTable :columns="columns" :rows="filtered" :loading="loading" empty-text="Belum ada bagian.">
        <template #cell:name="{ row }">
          <div class="dom-tree-cell" :style="{ paddingLeft: `${(row.level - 1) * 18}px` }">
            <UiIcon v-if="row.level > 1" name="bx-corner-down-right" class="dom-tree-icon" />
            <span>
              <span class="ui-cell-strong">{{ row.name }}</span>
              <span class="ui-cell-sub">{{ row.code }} · level {{ row.level }}</span>
            </span>
          </div>
        </template>
        <template #cell:parent_name="{ row }">{{ row.parent_name || '—' }}</template>
        <template #cell:usage="{ row }">
          <span class="dom-metric">{{ row.position_count }} jabatan</span>
          <span class="ui-cell-sub">{{ row.employee_count }} karyawan aktif</span>
        </template>
        <template #cell:status="{ row }">
          <UiStatusBadge :active="row.is_active" />
        </template>
        <template #cell:actions="{ row }">
          <div class="dom-row-actions">
            <UiActionButton
              v-if="canCreate('department')"
              resource="department"
              action="create"
              icon="bx-plus"
              icon-only
              size="sm"
              variant="ghost"
              title="Tambah sub-bagian"
              @click="openCreate(String(row.id))"
            />
            <UiActionButton
              v-if="canUpdate('department')"
              resource="department"
              action="update"
              icon="bx-edit"
              icon-only
              size="sm"
              variant="ghost"
              title="Ubah bagian"
              @click="openEdit(row)"
            />
            <UiActionButton
              v-if="canDelete('department')"
              resource="department"
              action="delete"
              icon="bx-trash"
              icon-only
              size="sm"
              variant="ghost"
              title="Hapus bagian"
              @click="askDelete(row)"
            />
          </div>
        </template>
      </UiDataTable>
    </UiCard>

    <DepartmentFormModal
      :open="form.open"
      :item="form.item"
      :departments="rows"
      :default-parent-id="form.defaultParentId"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus bagian?"
      :message="confirm.row ? `Bagian ${confirm.row.name} akan dihapus. Bagian yang masih punya sub-bagian, jabatan, atau riwayat karyawan tidak dapat dihapus.` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>


