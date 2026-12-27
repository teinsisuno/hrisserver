<script setup>
import { computed, ref, watch } from 'vue'

import { api } from '@/lib/api'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  employee: { type: Object, default: null },
  reason: { type: String, default: '' },
  options: { type: Object, default: () => ({ references: {} }) },
})

const emit = defineEmits(['close', 'success'])
const toast = useToast()

const TITLES = {
  promotion: 'Promosi Karyawan',
  demotion: 'Demosi Karyawan',
  mutation: 'Mutasi Karyawan',
  rotation: 'Rotasi Karyawan',
  transfer: 'Transfer Karyawan',
  appointment: 'Pengangkatan Karyawan',
}

const TUJUAN_KONTRAK = {
  value: 'contract', label: 'Kontrak (PKWT)',
  employment_status: 'contract', contract_type: 'pkwt',
}
const TUJUAN_TETAP = {
  value: 'permanent', label: 'Tetap (PKWTT)',
  employment_status: 'permanent', contract_type: 'pkwtt',
}
const TUJUAN_HARIAN_LEPAS = {
  value: 'harian_lepas', label: 'Harian Lepas (HL)',
  employment_status: 'contract', contract_type: 'harian_lepas',
}

const submitting = ref(false)
const errors = ref({})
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
    effective_date: localDate(1),
    work_base_id: '',
    department_id: '',
    position_id: '',
    status_tujuan: '',
    contract_duration_months: '',
    notes: '',
  }
}

const title = computed(() => TITLES[props.reason] ?? 'Pergerakan Karyawan')
const isTransfer = computed(() => props.reason === 'transfer')
const isMutation = computed(() => props.reason === 'mutation')
const isAppointment = computed(() => props.reason === 'appointment')
const isDemotion = computed(() => props.reason === 'demotion')
const isContractChange = computed(() => isAppointment.value || isDemotion.value)
const changeReason = computed(() => (isMutation.value || isTransfer.value ? 'transfer' : props.reason))

const statusBerjalan = computed(() => props.employee?.placement?.employment_status ?? null)
const jenisBerjalan = computed(() => props.employee?.placement?.contract_type ?? null)
const labelBerjalan = computed(() => {
  if (!statusBerjalan.value) return '—'
  const entries = props.options?.references?.employment_status ?? []
  return entries.find((item) => item.code === statusBerjalan.value)?.label
    ?? statusBerjalan.value
})

const targetOptions = computed(() => {
  if (isDemotion.value) {
    if (statusBerjalan.value === 'permanent') return [TUJUAN_KONTRAK]
    if (statusBerjalan.value === 'contract' && jenisBerjalan.value !== 'harian_lepas') {
      return [TUJUAN_HARIAN_LEPAS]
    }
    return []
  }
  if (!isAppointment.value || statusBerjalan.value === 'permanent') return []
  if (statusBerjalan.value !== 'contract') return [TUJUAN_KONTRAK]
  if (jenisBerjalan.value === 'harian_lepas') return [TUJUAN_KONTRAK]
  if (jenisBerjalan.value === 'pkwt') return [TUJUAN_TETAP]
  return [TUJUAN_KONTRAK, TUJUAN_TETAP]
})

const targetTerpilih = computed(() =>
  targetOptions.value.find((item) => item.value === form.value.status_tujuan)
  ?? targetOptions.value[0]
  ?? null,
)
const tanpaTujuan = computed(() => isContractChange.value && targetOptions.value.length === 0)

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

watch(() => form.value.department_id, (value, previous) => {
  if (value === previous) return
  form.value.position_id = ''
})

watch(() => props.open, (open) => {
  if (!open) return
  errors.value = {}
  form.value = emptyForm()
  form.value.status_tujuan = targetOptions.value[0]?.value ?? ''
  const contractEnd = props.employee?.contract?.end_date ?? props.employee?.latest_contract?.end_date
  if (isContractChange.value && contractEnd) {
    form.value.effective_date = dayAfter(contractEnd)
  }
})

function numberOrNull(value) {
  if (value === '' || value === null || value === undefined) return null
  const number = Number(value)
  return Number.isFinite(number) ? number : null
}

async function submit() {
  errors.value = {}
  if (!form.value.effective_date) {
    errors.value = { effective_date: 'Tanggal berlaku wajib diisi.' }
    return
  }
  if (isTransfer.value && !form.value.work_base_id) {
    errors.value = { work_base_id: 'Base kerja tujuan wajib dipilih.' }
    return
  }
  if (tanpaTujuan.value) return

  const payload = {
    change_reason: changeReason.value,
    effective_date: form.value.effective_date,
    work_base_id: isTransfer.value ? numberOrNull(form.value.work_base_id) : null,
    department_id: isTransfer.value ? null : numberOrNull(form.value.department_id),
    position_id: isTransfer.value ? null : numberOrNull(form.value.position_id),
    employment_status: isContractChange.value ? (targetTerpilih.value?.employment_status ?? null) : null,
    contract_type: isContractChange.value ? (targetTerpilih.value?.contract_type ?? null) : null,
    contract_duration_months: isContractChange.value && targetTerpilih.value?.contract_type === 'pkwt'
      ? numberOrNull(form.value.contract_duration_months)
      : null,
    notes: form.value.notes.trim() || null,
  }
  if (payload.contract_duration_months === null && targetTerpilih.value?.contract_type === 'pkwt' && isContractChange.value) {
    errors.value = { contract_duration_months: 'Durasi kontrak (bulan) wajib untuk PKWT.' }
    return
  }

  submitting.value = true
  try {
    const created = await api.post(`/core/employees/${props.employee.id}/movements`, payload)
    toast.success('Pergerakan karyawan berhasil dicatat.')
    emit('success', created)
  } catch (cause) {
    if (cause?.fields && Object.keys(cause.fields).length) {
      errors.value = cause.fields
    } else {
      toast.error(cause?.message || 'Gagal menyimpan pergerakan.')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <UiModal
    :open="open"
    :title="title"
    size="lg"
    :closeable="!submitting"
    @close="emit('close')"
  >
    <div v-if="employee" class="dom-form-stack">
      <p class="ui-text-sm">
        Karyawan: <strong>{{ employee.name }}</strong><span v-if="employee.employee_code"> · {{ employee.employee_code }}</span>
      </p>

      <UiField label="Tanggal Berlaku" required :error="errors.effective_date" hint="Periode kerja yang berjalan ditutup sehari sebelumnya, dan masa kerja diteruskan.">
        <input v-model="form.effective_date" type="date" class="ui-control" />
      </UiField>

      <template v-if="isContractChange">
        <UiAlert v-if="tanpaTujuan" variant="warning" title="Tidak ada tujuan">
          Tidak ada tujuan {{ isDemotion ? 'demosi' : 'pengangkatan' }} yang tersedia untuk status
          <strong>{{ labelBerjalan }}</strong>.
        </UiAlert>
        <template v-else>
          <UiField
            label="Status Tujuan"
            required
            :error="errors.employment_status || errors.contract_type"
            :hint="`${labelBerjalan} → ${targetTerpilih?.label ?? '—'} · masa kerja diteruskan, tidak dihitung ulang.`"
          >
            <UiSelect v-model="form.status_tujuan" :options="targetOptions" :disabled="submitting" />
          </UiField>
          <UiField
            v-if="targetTerpilih?.contract_type === 'pkwt'"
            label="Durasi Kontrak (bulan)"
            required
            :error="errors.contract_duration_months"
            hint="Tanggal berakhir dihitung sistem: tanggal mulai + durasi."
          >
            <input v-model="form.contract_duration_months" type="number" min="1" class="ui-control" />
          </UiField>
          <p class="ui-hint">
            Kontrak yang sedang berlaku otomatis ditutup sehari sebelum tanggal berlaku. Kontrak baru
            dibuat otomatis dengan nomor dari sistem; tanggal berakhir = tanggal mulai + durasi.
          </p>
        </template>
      </template>

      <UiField v-if="isTransfer" label="Base Kerja Tujuan" required :error="errors.work_base_id" hint="Karyawan pindah tempat kerja; bagian dan jabatannya tidak berubah.">
        <UiSelect v-model="form.work_base_id" :options="workBases" placeholder="Pilih base kerja" :disabled="submitting" />
      </UiField>

      <template v-else>
        <UiField
          label="Bagian"
          :error="errors.department_id"
          :hint="isAppointment ? 'Biarkan kosong bila pengangkatan tidak mengubah bagian.' : ''"
        >
          <UiSelect v-model="form.department_id" :options="departments" :placeholder="isAppointment ? 'Tidak berubah' : 'Pilih bagian'" :disabled="submitting" />
        </UiField>
        <UiField
          label="Jabatan"
          :error="errors.position_id"
          :hint="isAppointment ? 'Biarkan kosong bila pengangkatan tidak mengubah jabatan.' : ''"
        >
          <UiSelect v-model="form.position_id" :options="positions" :placeholder="isAppointment ? 'Tidak berubah' : 'Pilih jabatan'" :disabled="submitting" />
        </UiField>
      </template>

      <UiField label="Catatan" :error="errors.notes">
        <textarea v-model="form.notes" rows="3" class="ui-control ui-textarea" placeholder="Nomor surat, pertimbangan, atau keterangan lain (opsional)" />
      </UiField>

      <p v-if="errors.employee" class="ui-error">{{ errors.employee }}</p>
    </div>

    <template #footer>
      <UiButton variant="secondary" :disabled="submitting" @click="emit('close')">Batal</UiButton>
      <UiButton variant="primary" :loading="submitting" :disabled="tanpaTujuan" @click="submit">Simpan</UiButton>
    </template>
  </UiModal>
</template>
