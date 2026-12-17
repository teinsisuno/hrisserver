<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { api } from '@/lib/api'
import { formatDateShort } from '@/lib/format'
import { useToast } from '@/composables/useToast'
import EmployeeFields from './components/EmployeeFields.vue'

const router = useRouter()
const toast = useToast()

const options = ref({ work_bases: [], departments: [], positions: [], references: {}, family_relations: [] })
const loading = ref(true)
const saving = ref(false)
const step = ref(0)
const photo = ref(null)
const errors = ref({})
const loadError = ref('')

const steps = [
  { key: 'pribadi', label: 'Data Pribadi', description: 'Identitas & profil' },
  { key: 'kepegawaian', label: 'Kepegawaian', description: 'Penempatan awal' },
  { key: 'keluarga', label: 'Keluarga', description: 'Opsional' },
  { key: 'ringkasan', label: 'Ringkasan', description: 'Periksa & simpan' },
]

const form = reactive({
  employee: { employee_code: '', nip: '', nik: '', name: '' },
  profile: {
    gender: '', place_of_birth: '', date_of_birth: '', religion: '', blood_type: '',
    marital_status: '', address: '', postal_code: '', phone: '', email: '', npwp: '',
    ptkp: '', bpjs_ketenagakerjaan: '', bpjs_kesehatan: '', bank_name: '',
    bank_account_number: '', bank_account_name: '', bank_cabang: '',
  },
  placement: {
    work_base_id: '', department_id: '', position_id: '', salary_grade_id: '',
    employment_status: '', contract_type: '', payroll_cycle: 'monthly',
    start_date: new Date().toISOString().slice(0, 10), tenure_start_date: '',
  },
  families: [],
})

const departments = computed(() => options.value.departments ?? [])
const positions = computed(() =>
  (options.value.positions ?? []).filter(
    (position) => !form.placement.department_id || Number(position.department_id) === Number(form.placement.department_id),
  ),
)
const relations = computed(() => options.value.family_relations ?? [])
const contractOptions = computed(() => options.value.references?.contract_type ?? [])
const employmentOptions = computed(() => options.value.references?.employment_status ?? [])
const cycleOptions = computed(() => options.value.references?.payroll_cycle ?? [])

const summaryPlacement = computed(() => {
  const base = options.value.work_bases?.find((item) => Number(item.id) === Number(form.placement.work_base_id))
  const department = departments.value.find((item) => Number(item.id) === Number(form.placement.department_id))
  const position = positions.value.find((item) => Number(item.id) === Number(form.placement.position_id))
  return {
    base: base ? `${base.code} — ${base.name}` : '—',
    department: department?.name ?? '—',
    position: position?.name ?? '—',
  }
})

function referenceLabel(group, code) {
  const item = (options.value.references?.[group] ?? []).find((entry) => entry.code === code)
  return item?.label ?? code
}

function addFamily() {
  form.families.push({
    relation: 'child', name: '', gender: '', nik: '', date_of_birth: '',
    education: '', occupation: '', is_dependent: true, is_emergency_contact: false,
    emergency_phone: '',
  })
}

function removeFamily(index) {
  form.families.splice(index, 1)
}

function validateStep(index) {
  const fields = {}
  if (index === 0) {
    if (!form.employee.name.trim()) fields.name = 'Nama karyawan wajib diisi.'
    if (form.employee.nik && !/^\d{16}$/.test(form.employee.nik)) fields.nik = 'NIK harus 16 digit angka.'
    if (form.profile.email && !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(form.profile.email)) fields.email = 'Format email tidak valid.'
  }
  if (index === 1) {
    if (!form.placement.work_base_id) fields.work_base_id = 'Work base wajib dipilih.'
    if (!form.placement.department_id) fields.department_id = 'Bagian wajib dipilih.'
    if (!form.placement.position_id) fields.position_id = 'Jabatan wajib dipilih.'
    if (!form.placement.employment_status) fields.employment_status = 'Status kepegawaian wajib dipilih.'
    if (form.placement.employment_status === 'contract' && !form.placement.contract_type) fields.contract_type = 'Tipe kontrak wajib diisi.'
    if (!form.placement.start_date) fields.start_date = 'Tanggal mulai wajib diisi.'
  }
  if (index === 2) {
    form.families.forEach((family, position) => {
      if (!family.name.trim()) fields[`families.${position}.name`] = 'Nama anggota keluarga wajib diisi.'
    })
  }
  errors.value = fields
  return Object.keys(fields).length === 0
}

function next() {
  if (!validateStep(step.value)) return
  step.value = Math.min(step.value + 1, steps.length - 1)
}

function previous() {
  step.value = Math.max(step.value - 1, 0)
}

function buildPayload() {
  return {
    employee: {
      employee_code: form.employee.employee_code.trim() || null,
      nip: form.employee.nip.trim() || null,
      nik: form.employee.nik.trim() || null,
      name: form.employee.name.trim(),
    },
    profile: { ...form.profile },
    placement: {
      work_base_id: Number(form.placement.work_base_id),
      department_id: Number(form.placement.department_id),
      position_id: Number(form.placement.position_id),
      employment_status: form.placement.employment_status,
      contract_type: form.placement.contract_type || null,
      payroll_cycle: form.placement.payroll_cycle || null,
      start_date: form.placement.start_date,
      tenure_start_date: form.placement.tenure_start_date || null,
      change_reason: 'initial',
    },
    families: form.families.map((family) => ({ ...family })),
  }
}

async function submit() {
  if (!validateStep(0) || !validateStep(1) || !validateStep(2)) {
    step.value = Object.keys(errors.value).some((key) => key.startsWith('families')) ? 2 : Object.keys(errors.value).some((key) => ['work_base_id', 'department_id', 'position_id', 'employment_status', 'contract_type', 'start_date'].includes(key)) ? 1 : 0
    return
  }
  saving.value = true
  errors.value = {}
  try {
    const created = await api.post('/core/employees', buildPayload())
    if (photo.value) {
      const data = new FormData()
      data.append('file', photo.value)
      try {
        await api.upload(`/core/employees/${created.id}/photo`, data)
      } catch (cause) {
        toast.error(cause?.message || 'Karyawan tersimpan, tetapi foto gagal diunggah.')
      }
    }
    toast.success('Karyawan ditambahkan.')
    router.push(`/admin/employee/daftar-karyawan/detail/${created.id}`)
  } catch (cause) {
    if (cause?.fields) errors.value = cause.fields
    toast.error(cause?.message || 'Gagal menyimpan karyawan.')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  try {
    options.value = await api.get('/core/employees/form-options')
  } catch (cause) {
    loadError.value = cause?.message || 'Gagal memuat pilihan formulir.'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Tambah Karyawan" subtitle="Satu kali simpan: identitas, profil, penempatan awal, dan keluarga.">
      <template #actions>
        <UiButton variant="secondary" size="sm" @click="router.push('/admin/employee/daftar-karyawan')">Kembali</UiButton>
      </template>
    </UiPageHeader>

    <UiAlert v-if="loadError" variant="danger" title="Formulir tidak lengkap">{{ loadError }}</UiAlert>

    <UiStepper :steps="steps" :model-value="step" :clickable="false" />

    <UiCard>
      <div v-if="loading" class="ui-empty"><div class="ui-spinner" /><p>Memuat pilihan formulir…</p></div>

      <template v-else>
        <div v-if="step === 0">
          <EmployeeFields :form="form" :options="options" :errors="errors" mode="create" />
          <UiField class="ui-field" label="Foto" hint="JPG atau PNG, maksimal 2 MB. Boleh menyusul.">
            <UiFileInput v-model="photo" accept="image/jpeg,image/png" :max-size="2 * 1024 * 1024" />
          </UiField>
        </div>

        <div v-else-if="step === 1" class="ui-form-grid">
          <UiField class="ui-col-4" label="Work base" required :error="errors.work_base_id">
            <UiSelect v-model="form.placement.work_base_id" :options="options.work_bases.map((item) => ({ value: item.id, label: `${item.code} — ${item.name}` }))" placeholder="Pilih work base" />
          </UiField>
          <UiField class="ui-col-4" label="Bagian" required :error="errors.department_id">
            <UiSelect
              v-model="form.placement.department_id"
              :options="departments.map((item) => ({ value: item.id, label: item.name }))"
              placeholder="Pilih bagian"
              @update:model-value="form.placement.position_id = ''"
            />
          </UiField>
          <UiField class="ui-col-4" label="Jabatan" required :error="errors.position_id">
            <UiSelect v-model="form.placement.position_id" :options="positions.map((item) => ({ value: item.id, label: item.name }))" placeholder="Pilih jabatan" />
          </UiField>

          <UiField class="ui-col-4" label="Status kepegawaian" required :error="errors.employment_status">
            <UiSelect v-model="form.placement.employment_status" :options="employmentOptions.map((item) => ({ value: item.code, label: item.label }))" placeholder="Pilih status" />
          </UiField>
          <UiField class="ui-col-4" label="Tipe kontrak" :error="errors.contract_type" :hint="form.placement.employment_status === 'contract' ? 'Wajib untuk status Kontrak.' : 'Opsional.'">
            <UiSelect v-model="form.placement.contract_type" :options="contractOptions.map((item) => ({ value: item.code, label: item.label }))" placeholder="Pilih tipe" />
          </UiField>
          <UiField class="ui-col-4" label="Siklus payroll" :error="errors.payroll_cycle">
            <UiSelect v-model="form.placement.payroll_cycle" :options="cycleOptions.map((item) => ({ value: item.code, label: item.label }))" placeholder="Pilih siklus" />
          </UiField>

          <UiField class="ui-col-4" label="Tanggal masuk" required :error="errors.start_date">
            <input v-model="form.placement.start_date" type="date" class="ui-control" :class="{ 'is-invalid': errors.start_date }" />
          </UiField>
          <UiField class="ui-col-4" label="Acuan masa kerja" :error="errors.tenure_start_date" hint="Kosongkan bila sama dengan tanggal masuk.">
            <input v-model="form.placement.tenure_start_date" type="date" class="ui-control" />
          </UiField>
        </div>

        <div v-else-if="step === 2">
          <p class="ui-text-sm">Anggota keluarga boleh dikosongkan. Data ini dipakai untuk tanggungan dan kontak darurat.</p>
          <div v-for="(family, index) in form.families" :key="index" class="ui-card dom-family-row">
            <div class="ui-form-grid">
              <UiField class="ui-col-4" label="Hubungan" required :error="errors[`families.${index}.relation`]">
                <UiSelect v-model="family.relation" :options="relations.map((item) => ({ value: item.code, label: item.label }))" />
              </UiField>
              <UiField class="ui-col-4" label="Nama" required :error="errors[`families.${index}.name`]">
                <input v-model="family.name" class="ui-control" />
              </UiField>
              <UiField class="ui-col-4" label="Jenis kelamin" :error="errors[`families.${index}.gender`]">
                <UiSelect v-model="family.gender" :options="options.references?.gender?.map((item) => ({ value: item.code, label: item.label })) ?? []" placeholder="Pilih" />
              </UiField>
              <UiField class="ui-col-4" label="NIK" :error="errors[`families.${index}.nik`]">
                <input v-model="family.nik" class="ui-control" />
              </UiField>
              <UiField class="ui-col-4" label="Tanggal lahir" :error="errors[`families.${index}.date_of_birth`]">
                <input v-model="family.date_of_birth" type="date" class="ui-control" />
              </UiField>
              <UiField class="ui-col-4" label="Pendidikan" :error="errors[`families.${index}.education`]">
                <input v-model="family.education" class="ui-control" />
              </UiField>
              <UiField class="ui-col-4" label="Pekerjaan" :error="errors[`families.${index}.occupation`]">
                <input v-model="family.occupation" class="ui-control" />
              </UiField>
              <UiField class="ui-col-4" label="Telepon darurat" :error="errors[`families.${index}.emergency_phone`]">
                <input v-model="family.emergency_phone" class="ui-control" />
              </UiField>
              <div class="ui-col-12 dom-inline">
                <label class="dom-switch">
                  <input v-model="family.is_dependent" type="checkbox" class="ui-switch" />
                  <span class="dom-switch__title">Tanggungan</span>
                </label>
                <label class="dom-switch">
                  <input v-model="family.is_emergency_contact" type="checkbox" class="ui-switch" />
                  <span class="dom-switch__title">Kontak darurat</span>
                </label>
                <UiButton variant="ghost" size="sm" @click="removeFamily(index)">Hapus baris</UiButton>
              </div>
            </div>
          </div>
          <UiButton variant="secondary" size="sm" @click="addFamily"><UiIcon name="bx-plus" /><span>Tambah anggota keluarga</span></UiButton>
        </div>

        <div v-else>
          <div class="dom-kv">
            <div class="dom-kv__item"><p class="dom-kv__label">Nama</p><p class="dom-kv__value">{{ form.employee.name || '—' }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Kode</p><p class="dom-kv__value">{{ form.employee.employee_code || 'Dibuat otomatis' }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">NIK</p><p class="dom-kv__value">{{ form.employee.nik || '—' }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Work base</p><p class="dom-kv__value">{{ summaryPlacement.base }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Bagian</p><p class="dom-kv__value">{{ summaryPlacement.department }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Jabatan</p><p class="dom-kv__value">{{ summaryPlacement.position }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Status kepegawaian</p><p class="dom-kv__value">{{ referenceLabel('employment_status', form.placement.employment_status) || '—' }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Tipe kontrak</p><p class="dom-kv__value">{{ referenceLabel('contract_type', form.placement.contract_type) || '—' }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Tanggal masuk</p><p class="dom-kv__value">{{ formatDateShort(form.placement.start_date) }}</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Keluarga</p><p class="dom-kv__value">{{ form.families.length }} anggota</p></div>
            <div class="dom-kv__item"><p class="dom-kv__label">Foto</p><p class="dom-kv__value">{{ photo ? photo.name : 'Belum dipilih' }}</p></div>
          </div>
        </div>
      </template>
    </UiCard>

    <div class="ui-toolbar dom-form-actions">
      <UiButton v-if="step > 0" variant="secondary" :disabled="saving" @click="previous">Sebelumnya</UiButton>
      <UiButton v-if="step < steps.length - 1" variant="primary" @click="next">Lanjut</UiButton>
      <UiButton v-else variant="primary" :loading="saving" @click="submit">Simpan karyawan</UiButton>
    </div>
  </div>
</template>
