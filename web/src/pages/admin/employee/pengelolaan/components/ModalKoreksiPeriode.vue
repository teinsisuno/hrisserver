<script setup>
import { computed, ref, watch } from 'vue'

import { api } from '@/lib/api'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  employeeId: { type: [Number, String], required: true },
  period: { type: Object, default: null },
  options: { type: Object, default: () => ({ references: {} }) },
})

const emit = defineEmits(['close', 'success'])
const toast = useToast()

const submitting = ref(false)
const errors = ref({})
const form = ref(emptyForm())
const original = ref(emptyForm())
let hydrating = false

function emptyForm() {
  return {
    work_base_id: '',
    department_id: '',
    position_id: '',
    salary_grade_id: '',
    employment_status: '',
    contract_type: '',
    payroll_cycle: '',
    change_reason: '',
    notes: '',
    start_date: '',
    end_date: '',
    tenure_start_date: '',
  }
}

function valueOrEmpty(value) {
  return value === null || value === undefined ? '' : value
}

function periodToForm(period) {
  if (!period) return emptyForm()
  return {
    work_base_id: valueOrEmpty(period.work_base_id),
    department_id: valueOrEmpty(period.department_id),
    position_id: valueOrEmpty(period.position_id),
    salary_grade_id: valueOrEmpty(period.salary_grade_id),
    employment_status: valueOrEmpty(period.employment_status),
    contract_type: valueOrEmpty(period.contract_type),
    payroll_cycle: valueOrEmpty(period.payroll_cycle),
    change_reason: valueOrEmpty(period.change_reason),
    notes: valueOrEmpty(period.notes),
    start_date: valueOrEmpty(period.start_date),
    end_date: valueOrEmpty(period.end_date),
    tenure_start_date: valueOrEmpty(period.tenure_start_date),
  }
}

const workBases = computed(() =>
  (props.options?.work_bases ?? []).map((item) => ({ value: item.id, label: `${item.code} — ${item.name}` })),
)
const departments = computed(() =>
  (props.options?.departments ?? []).map((item) => ({ value: item.id, label: item.name })),
)
const positions = computed(() =>
  (props.options?.positions ?? [])
    .filter((item) => !form.value.department_id || item.department_id === Number(form.value.department_id))
    .map((item) => ({ value: item.id, label: item.name })),
)
const salaryGrades = computed(() =>
  (props.options?.salary_grades ?? []).map((item) => ({ value: item.id, label: item.name })),
)
const contractTypes = computed(() =>
  (props.options?.references?.contract_type ?? []).map((item) => ({ value: item.code, label: item.label })),
)
const payrollCycles = computed(() =>
  (props.options?.references?.payroll_cycle ?? []).map((item) => ({ value: item.code, label: item.label })),
)
const changeReasons = computed(() =>
  (props.options?.references?.change_reason ?? [])
    .filter((item) => item.code !== 'historical')
    .map((item) => ({ value: item.code, label: item.label })),
)
const terminationCodes = computed(
  () => new Set((props.options?.references?.termination_type ?? []).map((item) => item.code)),
)
const statusOptions = computed(() => {
  const entries = props.options?.references?.employment_status ?? []
  const options = entries
    .filter((item) => !terminationCodes.value.has(item.code))
    .map((item) => ({ value: item.code, label: item.label }))
  const current = original.value.employment_status
  if (current && !options.some((item) => item.value === current)) {
    const termination = (props.options?.references?.termination_type ?? []).find((item) => item.code === current)
    options.push({ value: current, label: termination?.label ?? current })
  }
  return options
})

watch(() => form.value.department_id, (value, previous) => {
  if (hydrating || value === previous) return
  form.value.position_id = ''
})

watch(() => props.open, (open) => {
  if (!open) return
  errors.value = {}
  hydrating = true
  const initial = periodToForm(props.period)
  original.value = { ...initial }
  form.value = { ...initial }
  hydrating = false
})

function normalize(value) {
  return value === null || value === undefined ? '' : String(value).trim()
}

async function submit() {
  errors.value = {}
  const payload = {}
  const intFields = ['work_base_id', 'department_id', 'position_id', 'salary_grade_id']
  const textFields = [
    'employment_status', 'contract_type', 'payroll_cycle',
    'change_reason', 'notes', 'start_date', 'end_date', 'tenure_start_date',
  ]
  for (const field of intFields) {
    const before = normalize(original.value[field])
    const after = normalize(form.value[field])
    if (before !== after) payload[field] = after === '' ? null : Number(after)
  }
  for (const field of textFields) {
    const before = normalize(original.value[field])
    const after = normalize(form.value[field])
    if (before !== after) payload[field] = after === '' ? null : after
  }
  if (Object.keys(payload).length === 0) {
    errors.value = { notes: 'Tidak ada perubahan yang dicatat.' }
    return
  }

  submitting.value = true
  try {
    const updated = await api.put(`/core/employees/${props.employeeId}/work-histories/${props.period.id}`, payload)
    toast.success('Periode kerja berhasil dikoreksi.')
    emit('success', updated)
  } catch (cause) {
    if (cause?.fields && Object.keys(cause.fields).length) {
      errors.value = cause.fields
      toast.error(cause.message || 'Periksa kembali isian yang ditandai.')
    } else {
      toast.error(cause?.message || 'Gagal menyimpan koreksi periode.')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <UiModal
    :open="open"
    title="Koreksi Periode Kerja"
    size="lg"
    :closeable="!submitting"
    @close="emit('close')"
  >
    <div v-if="period" class="dom-form-stack">
      <UiAlert variant="info" title="Koreksi periode">
        Perubahan yang membuat periode bertumpang tindih ditolak. Periode yang sudah dirujuk contract,
        pengakhiran, atau payroll hanya boleh diubah catatannya.
      </UiAlert>

      <div class="ui-form-grid">
        <UiField class="ui-col-6" label="Base Kerja" :error="errors.work_base_id">
          <UiSelect v-model="form.work_base_id" :options="workBases" placeholder="Belum ditempatkan" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Bagian" :error="errors.department_id">
          <UiSelect v-model="form.department_id" :options="departments" placeholder="Pilih bagian" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Jabatan" :error="errors.position_id">
          <UiSelect v-model="form.position_id" :options="positions" placeholder="Pilih jabatan" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Golongan Gaji" :error="errors.salary_grade_id">
          <UiSelect v-model="form.salary_grade_id" :options="salaryGrades" placeholder="Tanpa grade" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Status Kepegawaian" :error="errors.employment_status">
          <UiSelect v-model="form.employment_status" :options="statusOptions" placeholder="Pilih status" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Tipe Kontrak" :error="errors.contract_type">
          <UiSelect v-model="form.contract_type" :options="contractTypes" placeholder="Pilih tipe kontrak" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Siklus Payroll" :error="errors.payroll_cycle">
          <UiSelect v-model="form.payroll_cycle" :options="payrollCycles" placeholder="Pilih siklus" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-6" label="Alasan" :error="errors.change_reason">
          <UiSelect v-model="form.change_reason" :options="changeReasons" placeholder="Pilih alasan" :disabled="submitting" />
        </UiField>
        <UiField class="ui-col-4" label="Tanggal Mulai" required :error="errors.start_date">
          <input v-model="form.start_date" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-4" label="Tanggal Berakhir" :error="errors.end_date">
          <input v-model="form.end_date" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-4" label="Acuan Masa Kerja" :error="errors.tenure_start_date">
          <input v-model="form.tenure_start_date" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-12" label="Catatan" :error="errors.notes">
          <textarea v-model="form.notes" rows="2" class="ui-control ui-textarea" />
        </UiField>
      </div>
      <p v-if="errors.period" class="ui-error">{{ errors.period }}</p>
    </div>

    <template #footer>
      <UiButton variant="secondary" :disabled="submitting" @click="emit('close')">Batal</UiButton>
      <UiButton variant="primary" :loading="submitting" @click="submit">Simpan Koreksi</UiButton>
    </template>
  </UiModal>
</template>
