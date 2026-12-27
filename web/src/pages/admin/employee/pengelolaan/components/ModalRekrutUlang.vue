<script setup>
import { computed, ref, watch } from 'vue'

import { api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  employee: { type: Object, default: null },
  options: { type: Object, default: () => ({ references: {} }) },
})

const emit = defineEmits(['close', 'success'])
const toast = useToast()
const { canView } = usePermission()

const submitting = ref(false)
const loading = ref(false)
const errors = ref({})
const periods = ref([])
const form = ref(emptyForm())

function localDate(offsetDays = 0) {
  const date = new Date()
  date.setDate(date.getDate() + offsetDays)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function dayAfter(dateStr) {
  const [year, month, day] = String(dateStr).split('-').map(Number)
  return new Date(Date.UTC(year, month - 1, day + 1)).toISOString().slice(0, 10)
}

function emptyForm() {
  return {
    start_date: '',
    work_base_id: '',
    department_id: '',
    position_id: '',
    employment_status: '',
    contract_type: '',
    contract_duration_months: '',
    payroll_cycle: '',
    salary_grade_id: '',
    contract_number: '',
    notes: '',
  }
}

function valueOrEmpty(value) {
  return value === null || value === undefined ? '' : value
}

const terminationCodes = computed(
  () => new Set((props.options?.references?.termination_type ?? []).map((item) => item.code)),
)
const activeStatuses = computed(() =>
  (props.options?.references?.employment_status ?? [])
    .filter((item) => !terminationCodes.value.has(item.code))
    .map((item) => ({ value: item.code, label: item.label })),
)
const departments = computed(() =>
  (props.options?.departments ?? []).map((item) => ({ value: item.id, label: item.name })),
)
const workBases = computed(() =>
  (props.options?.work_bases ?? []).map((item) => ({ value: item.id, label: `${item.code} — ${item.name}` })),
)
const positions = computed(() =>
  (props.options?.positions ?? [])
    .filter((item) => !form.value.department_id || item.department_id === Number(form.value.department_id))
    .map((item) => ({ value: item.id, label: item.name })),
)
const contractTypes = computed(() =>
  (props.options?.references?.contract_type ?? []).map((item) => ({ value: item.code, label: item.label })),
)
const payrollCycles = computed(() =>
  (props.options?.references?.payroll_cycle ?? []).map((item) => ({ value: item.code, label: item.label })),
)
const salaryGrades = computed(() =>
  (props.options?.salary_grades ?? []).map((item) => ({ value: item.id, label: item.name })),
)
const showGrades = computed(() => canView('salary_grade') && salaryGrades.value.length > 0)
const needsDuration = computed(() => form.value.contract_type === 'pkwt')

watch(() => form.value.department_id, (value, previous) => {
  if (value === previous) return
  form.value.position_id = ''
})

watch(() => props.open, async (open) => {
  if (!open) return
  errors.value = {}
  form.value = emptyForm()
  periods.value = []
  if (!props.employee) return
  loading.value = true
  try {
    const items = await api.get(`/core/employees/${props.employee.id}/work-histories`)
    periods.value = items ?? []
    const newest = periods.value[0] ?? {}
    const statuses = new Set(activeStatuses.value.map((item) => item.value))
    let status = valueOrEmpty(newest.employment_status)
    if (!statuses.has(status)) {
      status = periods.value.find((period) => statuses.has(period.employment_status))?.employment_status ?? ''
    }
    let startDate = localDate(0)
    if (newest.end_date) {
      const next = dayAfter(newest.end_date)
      startDate = next > startDate ? next : startDate
    }
    form.value = {
      ...emptyForm(),
      start_date: startDate,
      work_base_id: valueOrEmpty(newest.work_base_id),
      department_id: valueOrEmpty(newest.department_id),
      position_id: valueOrEmpty(newest.position_id),
      employment_status: valueOrEmpty(status),
      contract_type: valueOrEmpty(newest.contract_type),
      payroll_cycle: valueOrEmpty(newest.payroll_cycle),
    }
  } catch (cause) {
    toast.error(cause?.message || 'Gagal memuat periode terakhir karyawan.')
  } finally {
    loading.value = false
  }
})

function numberOrNull(value) {
  if (value === '' || value === null || value === undefined) return null
  const number = Number(value)
  return Number.isFinite(number) ? number : null
}

async function submit() {
  errors.value = {}
  const next = {}
  if (!form.value.start_date) next.start_date = 'Tanggal mulai wajib diisi.'
  if (!form.value.work_base_id) next.work_base_id = 'Base kerja wajib dipilih.'
  if (!form.value.employment_status) next.employment_status = 'Status kepegawaian wajib dipilih.'
  if (!form.value.contract_type) next.contract_type = 'Tipe kontrak wajib dipilih.'
  const months = Number(form.value.contract_duration_months)
  if (needsDuration.value && (!Number.isFinite(months) || months <= 0)) {
    next.contract_duration_months = 'Durasi kontrak (bulan) wajib untuk PKWT.'
  }
  errors.value = next
  if (Object.keys(next).length) return

  submitting.value = true
  try {
    const created = await api.post(`/core/employees/${props.employee.id}/rehire`, {
      start_date: form.value.start_date,
      work_base_id: numberOrNull(form.value.work_base_id),
      department_id: numberOrNull(form.value.department_id),
      position_id: numberOrNull(form.value.position_id),
      salary_grade_id: numberOrNull(form.value.salary_grade_id),
      employment_status: form.value.employment_status || null,
      contract_type: form.value.contract_type || null,
      contract_duration_months: needsDuration.value ? numberOrNull(form.value.contract_duration_months) : null,
      contract_number: form.value.contract_number.trim() || null,
      payroll_cycle: form.value.payroll_cycle || null,
      notes: form.value.notes.trim() || null,
    })
    toast.success('Karyawan berhasil direkrut ulang.')
    emit('success', created)
  } catch (cause) {
    if (cause?.fields && Object.keys(cause.fields).length) {
      errors.value = cause.fields
      toast.error(cause.message || 'Periksa kembali isian yang ditandai.')
    } else {
      toast.error(cause?.message || 'Gagal menyimpan rekrut ulang.')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <UiModal
    :open="open"
    title="Rekrut Ulang Karyawan"
    size="lg"
    :closeable="!submitting"
    @close="emit('close')"
  >
    <div v-if="employee" class="dom-form-stack">
      <UiAlert variant="info" title="Karyawan direkrut ulang">
        <strong>{{ employee.name }}</strong><span v-if="employee.employee_code"> · {{ employee.employee_code }}</span>.
        Masa kerja dihitung ulang dari tanggal mulai kontrak baru. Periode dan pengakhiran lama tetap tersimpan sebagai riwayat.
      </UiAlert>
      <p v-if="loading" class="ui-text-sm">Memuat periode terakhir…</p>

      <div class="ui-form-grid" :class="{ 'is-loading': loading }">
        <UiField class="ui-col-6" label="Tanggal Mulai" required :error="errors.start_date" hint="Dipakai untuk periode kerja, kontrak, dan acuan masa kerja baru.">
          <input v-model="form.start_date" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Base Kerja" required :error="errors.work_base_id">
          <UiSelect v-model="form.work_base_id" :options="workBases" placeholder="Pilih base kerja" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Status Kepegawaian" required :error="errors.employment_status" hint="Status berakhir hanya lewat tombol Pengakhiran.">
          <UiSelect v-model="form.employment_status" :options="activeStatuses" placeholder="Pilih status" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Tipe Kontrak" required :error="errors.contract_type">
          <UiSelect v-model="form.contract_type" :options="contractTypes" placeholder="Pilih tipe kontrak" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Bagian" :error="errors.department_id">
          <UiSelect v-model="form.department_id" :options="departments" placeholder="Pilih bagian" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Jabatan" :error="errors.position_id">
          <UiSelect v-model="form.position_id" :options="positions" placeholder="Pilih jabatan" :disabled="submitting" />
        </UiField>
        <UiField v-if="needsDuration" class="ui-col-6" label="Durasi Kontrak (bulan)" required :error="errors.contract_duration_months" hint="Tanggal berakhir dihitung sistem dari tanggal mulai + durasi.">
          <input v-model="form.contract_duration_months" type="number" min="1" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Nomor Kontrak" :error="errors.contract_number" hint="Kosongkan agar sistem membuat nomor otomatis.">
          <input v-model="form.contract_number" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Siklus Payroll" :error="errors.payroll_cycle">
          <UiSelect v-model="form.payroll_cycle" :options="payrollCycles" placeholder="Ikuti periode terakhir" :disabled="submitting" />
        </UiField>
        <UiField v-if="showGrades" class="ui-col-6" label="Grade Gaji" :error="errors.salary_grade_id">
          <UiSelect v-model="form.salary_grade_id" :options="salaryGrades" placeholder="Tanpa grade" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-12" label="Catatan" :error="errors.notes">
          <textarea v-model="form.notes" rows="3" class="ui-control ui-textarea" placeholder="Nomor surat, pertimbangan, atau keterangan lain (opsional)" />
        </UiField>
      </div>
      <p v-if="errors.employee" class="ui-error">{{ errors.employee }}</p>
    </div>

    <template #footer>
      <UiButton variant="secondary" :disabled="submitting" @click="emit('close')">Batal</UiButton>
      <UiButton variant="primary" :loading="submitting" :disabled="loading" @click="submit">Simpan Rekrut Ulang</UiButton>
    </template>
  </UiModal>
</template>
