<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import PointFormModal from '../components/PointFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const workBases = ref([])
const selected = ref('')
const rows = ref([])
const loading = ref(false)
const error = ref('')
const form = reactive({ open: false, item: null, saving: false, errors: {} })
const confirm = reactive({ open: false, row: null, saving: false })

const columns = [
  { key: 'name', label: 'Titik absen' },
  { key: 'coordinate', label: 'Koordinat', width: 220 },
  { key: 'radius_meters', label: 'Radius', width: 100, align: 'num' },
  { key: 'is_primary', label: 'Utama', width: 90, align: 'center' },
  { key: 'status', label: 'Status', width: 110, align: 'center' },
  { key: 'actions', label: '', width: 90, align: 'center' },
]

const workBaseOptions = computed(() =>
  workBases.value.map((base) => ({ value: String(base.id), label: `${base.code} — ${base.name}` })),
)

const currentWorkBase = computed(() => workBases.value.find((base) => String(base.id) === String(selected.value)))

async function loadWorkBases() {
  try {
    const result = await api.get('/core/work-bases')
    workBases.value = result?.items ?? []
    if (!selected.value && workBases.value.length) selected.value = String(workBases.value[0].id)
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat work base.'
  }
}

async function loadPoints() {
  if (!selected.value) {
    rows.value = []
    return
  }
  loading.value = true
  error.value = ''
  try {
    rows.value = (await api.get(`/core/organization/work-bases/${selected.value}/points`)) ?? []
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat titik absen.'
  } finally {
    loading.value = false
  }
}

watch(selected, loadPoints)

function openCreate() {
  if (!selected.value) return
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
      await api.put(`/core/organization/work-bases/${selected.value}/points/${form.item.id}`, payload)
      toast.success('Titik absen diperbarui.')
    } else {
      await api.post(`/core/organization/work-bases/${selected.value}/points`, payload)
      toast.success('Titik absen ditambahkan.')
    }
    form.open = false
    await loadPoints()
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan titik absen.')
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
    await api.delete(`/core/organization/work-bases/${selected.value}/points/${confirm.row.id}`)
    toast.success('Titik absen dihapus.')
    confirm.open = false
    await loadPoints()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus titik absen.')
  } finally {
    confirm.saving = false
  }
}

function coordinate(row) {
  if (row.latitude === null || row.longitude === null) return 'Belum diisi'
  return `${Number(row.latitude).toFixed(6)}, ${Number(row.longitude).toFixed(6)}`
}

onMounted(async () => {
  await loadWorkBases()
  await loadPoints()
})
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Titik Absen" subtitle="Lokasi absensi per work base. Koordinat dan radius dipakai modul kehadiran.">
      <template #actions>
        <UiActionButton
          v-if="canCreate('work_base.point') && selected"
          resource="work_base.point"
          action="create"
          icon="bx-plus"
          label="Tambah titik"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat titik absen">
      <div class="dom-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="loadPoints">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <UiCard flush>
      <div class="ui-table-toolbar">
        <UiSelect
          v-model="selected"
          class="ui-control-sm dom-select-sm"
          :options="workBaseOptions"
          placeholder="Pilih work base"
        />
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ rows.length }} titik · {{ currentWorkBase?.name || '—' }}</span>
      </div>

      <UiDataTable :columns="columns" :rows="rows" :loading="loading" empty-text="Belum ada titik absen.">
        <template #cell:name="{ row }">
          <span class="ui-cell-strong">{{ row.name }}</span>
          <span class="ui-cell-sub">{{ row.is_primary ? 'Titik utama' : 'Titik tambahan' }}</span>
        </template>
        <template #cell:coordinate="{ row }">
          <span class="dom-mono">{{ coordinate(row) }}</span>
        </template>
        <template #cell:radius_meters="{ row }">{{ row.radius_meters ? `${row.radius_meters} m` : '—' }}</template>
        <template #cell:is_primary="{ row }">
          <UiBadge v-if="row.is_primary" variant="primary">Utama</UiBadge>
          <span v-else>—</span>
        </template>
        <template #cell:status="{ row }">
          <UiStatusBadge :active="row.is_active" />
        </template>
        <template #cell:actions="{ row }">
          <div class="dom-row-actions">
            <UiActionButton
              v-if="canUpdate('work_base.point')"
              resource="work_base.point"
              action="update"
              icon="bx-edit"
              icon-only
              size="sm"
              variant="ghost"
              title="Ubah titik"
              @click="openEdit(row)"
            />
            <UiActionButton
              v-if="canDelete('work_base.point')"
              resource="work_base.point"
              action="delete"
              icon="bx-trash"
              icon-only
              size="sm"
              variant="ghost"
              title="Hapus titik"
              @click="askDelete(row)"
            />
          </div>
        </template>
      </UiDataTable>
    </UiCard>

    <PointFormModal
      :open="form.open"
      :item="form.item"
      :work-base-id="selected"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus titik absen?"
      :message="confirm.row ? `Titik ${confirm.row.name} akan dihapus.` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>

