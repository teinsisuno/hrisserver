<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import PositionFormModal from '../components/PositionFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const rows = ref([])
const meta = ref({ page: 1, per_page: 20, total: 0, last_page: 1 })
const loading = ref(true)
const error = ref('')
const filters = reactive({ search: '', status: '', department_id: '', page: 1, per_page: 20 })

const departments = ref([])
const salaryGrades = ref([])
const allPositions = ref([])

const form = reactive({ open: false, item: null, saving: false, errors: {} })
const confirm = reactive({ open: false, row: null, saving: false })

const columns = [
  { key: 'code', label: 'Kode', width: 170 },
  { key: 'name', label: 'Jabatan' },
  { key: 'department_name', label: 'Bagian', width: 170 },
  { key: 'salary_grade_name', label: 'Golongan', width: 140 },
  { key: 'is_managerial', label: 'Manajerial', width: 100, align: 'center' },
  { key: 'status', label: 'Status', width: 100, align: 'center' },
  { key: 'actions', label: '', width: 92, align: 'center' },
]

const departmentOptions = computed(() =>
  departments.value.map((row) => ({
    value: String(row.id),
    label: `${'— '.repeat(Math.max(0, row.level - 1))}${row.name} (${row.code})`,
  })),
)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const query = new URLSearchParams({ page: String(filters.page), per_page: String(filters.per_page) })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    if (filters.status) query.set('status', filters.status)
    if (filters.department_id) query.set('department_id', filters.department_id)
    const result = await api.page(`/core/organization/positions?${query.toString()}`)
    rows.value = result.data ?? []
    meta.value = result.meta ?? meta.value
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat jabatan.'
  } finally {
    loading.value = false
  }
}

async function loadReferences() {
  try {
    const [deptList, gradeList, positionList] = await Promise.all([
      api.get('/core/organization/departments'),
      api.get('/core/organization/salary-grades?per_page=100'),
      api.get('/core/organization/positions?per_page=100'),
    ])
    departments.value = deptList ?? []
    salaryGrades.value = gradeList ?? []
    allPositions.value = positionList ?? []
  } catch {
    // Referensi hanya untuk form; kegagalan tidak memblokir daftar.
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
watch([() => filters.status, () => filters.department_id], () => {
  filters.page = 1
  load()
})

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
      await api.put(`/core/organization/positions/${form.item.id}`, payload)
      toast.success('Jabatan diperbarui.')
    } else {
      await api.post('/core/organization/positions', payload)
      toast.success('Jabatan ditambahkan.')
    }
    form.open = false
    await Promise.all([load(), loadReferences()])
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan jabatan.')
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
    await api.delete(`/core/organization/positions/${confirm.row.id}`)
    toast.success('Jabatan dihapus.')
    confirm.open = false
    if (rows.value.length === 1 && meta.value.page > 1) filters.page -= 1
    await Promise.all([load(), loadReferences()])
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus jabatan.')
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

onMounted(async () => {
  await Promise.all([load(), loadReferences()])
})
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Jabatan" subtitle="Jabatan berada di bawah satu bagian. Perubahan bagian jabatan tidak diizinkan agar riwayat karyawan tetap utuh.">
      <template #actions>
        <UiActionButton
          v-if="canCreate('position')"
          resource="position"
          action="create"
          icon="bx-plus"
          label="Tambah jabatan"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat jabatan">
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
          placeholder="Cari kode atau nama jabatan…"
          aria-label="Cari jabatan"
        />
        <select v-model="filters.department_id" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Filter bagian">
          <option value="">Semua bagian</option>
          <option v-for="option in departmentOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
        <select v-model="filters.status" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Status jabatan">
          <option value="">Semua status</option>
          <option value="active">Aktif</option>
          <option value="inactive">Nonaktif</option>
        </select>
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ meta.total }} jabatan</span>
      </div>

      <UiDataTable
        :columns="columns"
        :rows="rows"
        :loading="loading"
        empty-text="Belum ada jabatan."
        :page="meta.page"
        :per-page="meta.per_page"
        :total="meta.total"
        @update:page="goPage"
        @update:perPage="onPerPage"
      >
        <template #cell:code="{ row }">
          <span class="dom-code">{{ row.code }}</span>
        </template>
        <template #cell:name="{ row }">
          <span class="ui-cell-strong">{{ row.name }}</span>
          <span class="ui-cell-sub">{{ row.employee_count }} karyawan aktif</span>
        </template>
        <template #cell:salary_grade_name="{ row }">{{ row.salary_grade_name || '—' }}</template>
        <template #cell:is_managerial="{ row }">
          <UiBadge v-if="row.is_managerial" variant="info">Manajerial</UiBadge>
          <span v-else>—</span>
        </template>
        <template #cell:status="{ row }">
          <UiStatusBadge :active="row.is_active" />
        </template>
        <template #cell:actions="{ row }">
          <div class="dom-row-actions">
            <UiActionButton
              v-if="canUpdate('position')"
              resource="position"
              action="update"
              icon="bx-edit"
              icon-only
              size="sm"
              variant="ghost"
              title="Ubah jabatan"
              @click="openEdit(row)"
            />
            <UiActionButton
              v-if="canDelete('position')"
              resource="position"
              action="delete"
              icon="bx-trash"
              icon-only
              size="sm"
              variant="ghost"
              title="Hapus jabatan"
              @click="askDelete(row)"
            />
          </div>
        </template>
      </UiDataTable>
    </UiCard>

    <PositionFormModal
      :open="form.open"
      :item="form.item"
      :departments="departments"
      :positions="allPositions"
      :salary-grades="salaryGrades"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus jabatan?"
      :message="confirm.row ? `Jabatan ${confirm.row.name} akan dihapus. Jabatan yang masih dipakai riwayat karyawan atau menjadi atasan jabatan lain tidak dapat dihapus.` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>


