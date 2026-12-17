<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'

import { api } from '@/lib/api'
import { downloadFile } from '@/lib/download'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const { canCreate } = usePermission()
const toast = useToast()

const file = ref(null)
const preview = ref(null)
const result = ref(null)
const loading = ref(false)
const committing = ref(false)
const error = ref('')
const fileName = ref('')

const canCommit = computed(
  () => preview.value && preview.value.summary?.invalid === 0 && preview.value.summary?.total > 0 && canCreate('employee.import'),
)

const columns = [
  { key: 'line', label: 'Baris', width: 70, align: 'center' },
  { key: 'name', label: 'Nama' },
  { key: 'code', label: 'Kode', width: 140 },
  { key: 'status', label: 'Status', width: 110, align: 'center' },
  { key: 'errors', label: 'Masalah' },
]

async function downloadTemplate() {
  try {
    await downloadFile('/core/employees/import/template', 'templat-impor-karyawan.csv')
  } catch (cause) {
    toast.error(cause?.message || 'Gagal mengunduh templat.')
  }
}

async function doPreview() {
  if (!file.value) {
    error.value = 'Pilih berkas CSV terlebih dahulu.'
    return
  }
  loading.value = true
  error.value = ''
  preview.value = null
  result.value = null
  try {
    const data = new FormData()
    data.append('file', file.value)
    preview.value = await api.upload('/core/employees/import/preview', data)
    fileName.value = file.value.name
  } catch (cause) {
    error.value = cause?.fields?.file || cause?.message || 'Berkas tidak dapat dibaca.'
  } finally {
    loading.value = false
  }
}

async function doImport() {
  if (!file.value || !canCommit.value) return
  committing.value = true
  error.value = ''
  try {
    const data = new FormData()
    data.append('file', file.value)
    result.value = await api.upload('/core/employees/import', data)
    preview.value = null
    toast.success(`${result.value.summary.created} karyawan diimpor.`)
  } catch (cause) {
    error.value = cause?.message || 'Impor gagal.'
  } finally {
    committing.value = false
  }
}

function reset() {
  file.value = null
  preview.value = null
  result.value = null
  error.value = ''
  fileName.value = ''
}

function errorText(row) {
  return Object.values(row.errors ?? {}).join('; ')
}
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Impor Karyawan" subtitle="Unggah CSV, periksa pratinjau, lalu simpan. Semua baris harus sah sebelum dapat disimpan.">
      <template #actions>
        <UiButton variant="secondary" size="sm" @click="router.push('/admin/employee/daftar-karyawan')">Kembali</UiButton>
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Impor belum berhasil">{{ error }}</UiAlert>

    <UiCard title="1. Berkas" description="Gunakan templat resmi. Kolom wajib: name, work_base_code, department_code, position_code, employment_status, start_date.">
      <div class="dom-import-steps">
        <div class="ui-toolbar">
          <UiButton variant="secondary" size="sm" @click="downloadTemplate"><UiIcon name="bx-download" /><span>Unduh templat CSV</span></UiButton>
          <span class="ui-table-toolbar__spacer" />
          <span v-if="fileName" class="ui-text-xs">{{ fileName }}</span>
        </div>
        <UiFileInput v-model="file" accept=".csv,text/csv" :max-size="5 * 1024 * 1024" hint="CSV UTF-8, maksimal 5 MB dan 2000 baris." @update:model-value="preview = null; result = null" />
        <div class="ui-toolbar">
          <UiButton variant="secondary" :disabled="!file" :loading="loading" @click="doPreview">Pratinjau</UiButton>
          <UiButton v-if="preview || result" variant="ghost" @click="reset">Mulai ulang</UiButton>
        </div>
      </div>
    </UiCard>

    <UiCard v-if="preview" title="2. Pratinjau" description="Baris yang bermasalah tidak akan disimpan. Perbaiki berkas lalu unggah ulang.">
      <div class="dom-import-summary">
        <span><strong>{{ preview.summary.total }}</strong> baris</span>
        <span class="ui-badge ui-badge-success">{{ preview.summary.valid }} sah</span>
        <span v-if="preview.summary.invalid" class="ui-badge ui-badge-danger">{{ preview.summary.invalid }} bermasalah</span>
      </div>

      <UiDataTable :columns="columns" :rows="preview.rows" empty-text="Tidak ada baris pada berkas.">
        <template #cell:name="{ row }">{{ row.data.name || '—' }}</template>
        <template #cell:code="{ row }">{{ row.data.employee_code || 'Otomatis' }}</template>
        <template #cell:status="{ row }">
          <UiBadge :variant="row.status === 'ok' ? 'success' : 'danger'">{{ row.status === 'ok' ? 'Sah' : 'Periksa' }}</UiBadge>
        </template>
        <template #cell:errors="{ row }">
          <span v-if="row.status === 'ok'" class="ui-text-xs">—</span>
          <span v-else class="ui-error">{{ errorText(row) }}</span>
        </template>
      </UiDataTable>

      <div class="ui-toolbar dom-form-actions">
        <UiButton variant="primary" :disabled="!canCommit" :loading="committing" @click="doImport">
          Simpan {{ preview.summary.valid }} karyawan
        </UiButton>
      </div>
    </UiCard>

    <UiCard v-if="result" title="3. Selesai">
      <UiAlert variant="success" title="Impor berhasil">
        {{ result.summary.created }} karyawan dibuat dari {{ result.summary.total }} baris.
      </UiAlert>
      <div class="ui-toolbar dom-form-actions">
        <UiButton variant="secondary" @click="reset">Impor berkas lain</UiButton>
        <UiButton variant="primary" @click="router.push('/admin/employee/daftar-karyawan')">Buka daftar karyawan</UiButton>
      </div>
    </UiCard>
  </div>
</template>
