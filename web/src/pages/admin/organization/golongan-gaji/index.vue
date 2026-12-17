<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { ApiError, api } from '@/lib/api'
import { formatRupiah } from '@/lib/format'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import SalaryGradeFormModal from '../components/SalaryGradeFormModal.vue'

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
  { key: 'code', label: 'Kode', width: 110 },
  { key: 'name', label: 'Golongan' },
  { key: 'range', label: 'Rentang', width: 280 },
  { key: 'position_count', label: 'Jabatan', width: 90, align: 'num' },
  { key: 'status', label: 'Status', width: 100, align: 'center' },
  { key: 'actions', label: '', width: 92, align: 'center' },
]

async function load() {
  loading.value = true
  error.value = ''
  try {
    const query = new URLSearchParams({ page: String(filters.page), per_page: String(filters.per_page) })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    if (filters.status) query.set('status', filters.status)
    const result = await api.page(`/core/organization/salary-grades?${query.toString()}`)
    rows.value = result.data ?? []
    meta.value = result.meta ?? meta.value
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat golongan gaji.'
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
      await api.put(`/core/organization/salary-grades/${form.item.id}`, payload)
      toast.success('Golongan gaji diperbarui.')
    } else {
      await api.post('/core/organization/salary-grades', payload)
      toast.success('Golongan gaji ditambahkan.')
    }
    form.open = false
    await load()
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan golongan gaji.')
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
    await api.delete(`/core/organization/salary-grades/${confirm.row.id}`)
    toast.success('Golongan gaji dihapus.')
    confirm.open = false
    if (rows.value.length === 1 && meta.value.page > 1) filters.page -= 1
    await load()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus golongan gaji.')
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
    <UiPageHeader title="Golongan Gaji" subtitle="Rentang gaji sebagai rujukan jabatan. Nominal gaji karyawan tetap berada di riwayat gaji.">
      <template #actions>
        <UiActionButton
          v-if="canCreate('salary_grade')"
          resource="salary_grade"
          action="create"
          icon="bx-plus"
          label="Tambah golongan"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat golongan gaji">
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
          placeholder="Cari kode atau nama golongan…"
          aria-label="Cari golongan gaji"
        />
        <select v-model="filters.status" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Status golongan">
          <option value="">Semua status</option>
          <option value="active">Aktif</option>
          <option value="inactive">Nonaktif</option>
        </select>
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ meta.total }} golongan</span>
      </div>

      <UiDataTable
        :columns="columns"
        :rows="rows"
        :loading="loading"
        empty-text="Belum ada golongan gaji."
        :page="meta.page"
        :per-page="meta.per_page"
        :total="meta.total"
        @update:page="goPage"
        @update:perPage="onPerPage"
      >
        <template #cell:code="{ row }"><span class="dom-code">{{ row.code }}</span></template>
        <template #cell:name="{ row }">
          <span class="ui-cell-strong">{{ row.name }}</span>
          <span class="ui-cell-sub">{{ row.position_count }} jabatan memakai</span>
        </template>
        <template #cell:range="{ row }">
          <span class="dom-money">{{ formatRupiah(row.min_salary) }} – {{ formatRupiah(row.max_salary) }}</span>
        </template>
        <template #cell:status="{ row }"><UiStatusBadge :active="row.is_active" /></template>
        <template #cell:actions="{ row }">
          <div class="dom-row-actions">
            <UiActionButton
              v-if="canUpdate('salary_grade')"
              resource="salary_grade"
              action="update"
              icon="bx-edit"
              icon-only
              size="sm"
              variant="ghost"
              title="Ubah golongan"
              @click="openEdit(row)"
            />
            <UiActionButton
              v-if="canDelete('salary_grade')"
              resource="salary_grade"
              action="delete"
              icon="bx-trash"
              icon-only
              size="sm"
              variant="ghost"
              title="Hapus golongan"
              @click="askDelete(row)"
            />
          </div>
        </template>
      </UiDataTable>
    </UiCard>

    <SalaryGradeFormModal
      :open="form.open"
      :item="form.item"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus golongan gaji?"
      :message="confirm.row ? `Golongan ${confirm.row.name} akan dihapus. Golongan yang masih dipakai jabatan atau riwayat karyawan tidak dapat dihapus.` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>


