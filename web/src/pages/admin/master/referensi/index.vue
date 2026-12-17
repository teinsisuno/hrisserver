<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import ReferenceFormModal from './components/ReferenceFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const groups = ref([])
const selectedGroup = ref('')
const rows = ref([])
const loading = ref(false)
const error = ref('')
const filters = reactive({ search: '', status: '' })

const form = reactive({ open: false, item: null, saving: false, errors: {} })
const confirm = reactive({ open: false, row: null, saving: false })

const columns = [
  { key: 'code', label: 'Kode', width: 170 },
  { key: 'label', label: 'Label' },
  { key: 'color', label: 'Warna', width: 120 },
  { key: 'sort_order', label: 'Urutan', width: 80, align: 'num' },
  { key: 'status', label: 'Status', width: 100, align: 'center' },
  { key: 'actions', label: '', width: 92, align: 'center' },
]

const groupOptions = computed(() => groups.value.map((group) => ({ value: group.code, label: group.name })))
const currentGroup = computed(() => groups.value.find((group) => group.code === selectedGroup.value))

const filtered = computed(() => {
  const search = filters.search.trim().toLowerCase()
  return rows.value.filter((row) => {
    if (filters.status === 'active' && !row.is_active) return false
    if (filters.status === 'inactive' && row.is_active) return false
    if (!search) return true
    return row.code.toLowerCase().includes(search) || row.label.toLowerCase().includes(search)
  })
})

async function loadGroups() {
  try {
    groups.value = (await api.get('/core/reference-groups')) ?? []
    if (!selectedGroup.value && groups.value.length) selectedGroup.value = groups.value[0].code
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat grup referensi.'
  }
}

async function loadItems() {
  if (!selectedGroup.value) {
    rows.value = []
    return
  }
  loading.value = true
  error.value = ''
  try {
    rows.value = (await api.get(`/core/references?group=${encodeURIComponent(selectedGroup.value)}`)) ?? []
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat referensi.'
  } finally {
    loading.value = false
  }
}

watch(selectedGroup, loadItems)

function openCreate() {
  if (!selectedGroup.value) return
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
      await api.put(`/core/references/${form.item.id}`, payload)
      toast.success('Referensi diperbarui.')
    } else {
      await api.post('/core/references', payload)
      toast.success('Referensi ditambahkan.')
    }
    form.open = false
    await Promise.all([loadItems(), loadGroups()])
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan referensi.')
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
    await api.delete(`/core/references/${confirm.row.id}`)
    toast.success('Referensi dihapus.')
    confirm.open = false
    await Promise.all([loadItems(), loadGroups()])
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus referensi.')
  } finally {
    confirm.saving = false
  }
}

onMounted(async () => {
  await loadGroups()
  await loadItems()
})
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Referensi" subtitle="Katalog kode untuk status kepegawaian, tipe kontrak, siklus payroll, dan alasan perubahan.">
      <template #actions>
        <UiActionButton
          v-if="canCreate('reference') && selectedGroup"
          resource="reference"
          action="create"
          icon="bx-plus"
          label="Tambah referensi"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat referensi">
      <div class="dom-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="loadItems">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <UiCard flush>
      <div class="ui-table-toolbar">
        <UiSelect
          v-model="selectedGroup"
          class="ui-control-sm dom-select-md"
          :options="groupOptions"
          placeholder="Pilih grup"
        />
        <input
          v-model="filters.search"
          class="ui-control ui-table-search"
          type="search"
          placeholder="Cari kode atau label…"
          aria-label="Cari referensi"
        />
        <select v-model="filters.status" class="ui-control ui-control-sm ui-select dom-select-sm" aria-label="Status referensi">
          <option value="">Semua status</option>
          <option value="active">Aktif</option>
          <option value="inactive">Nonaktif</option>
        </select>
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ filtered.length }} item · {{ currentGroup?.name || '—' }}</span>
      </div>

      <UiDataTable :columns="columns" :rows="filtered" :loading="loading" empty-text="Belum ada referensi pada grup ini.">
        <template #cell:code="{ row }"><span class="dom-code">{{ row.code }}</span></template>
        <template #cell:label="{ row }">
          <span class="ui-cell-strong">{{ row.label }}</span>
          <span v-if="row.description" class="ui-cell-sub">{{ row.description }}</span>
        </template>
        <template #cell:color="{ row }">
          <span class="dom-color"><span class="dom-color__dot" :class="`is-${row.color}`" />{{ row.color }}</span>
        </template>
        <template #cell:status="{ row }"><UiStatusBadge :active="row.is_active" /></template>
        <template #cell:actions="{ row }">
          <div class="dom-row-actions">
            <UiActionButton
              v-if="canUpdate('reference')"
              resource="reference"
              action="update"
              icon="bx-edit"
              icon-only
              size="sm"
              variant="ghost"
              title="Ubah referensi"
              @click="openEdit(row)"
            />
            <UiActionButton
              v-if="canDelete('reference')"
              resource="reference"
              action="delete"
              icon="bx-trash"
              icon-only
              size="sm"
              variant="ghost"
              title="Hapus referensi"
              @click="askDelete(row)"
            />
          </div>
        </template>
      </UiDataTable>
    </UiCard>

    <ReferenceFormModal
      :open="form.open"
      :item="form.item"
      :groups="groups"
      :default-group="selectedGroup"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus referensi?"
      :message="confirm.row ? `Referensi ${confirm.row.label} (${confirm.row.code}) akan dihapus. Kode yang masih dipakai data lain tidak dapat dihapus; nonaktifkan saja.` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>

