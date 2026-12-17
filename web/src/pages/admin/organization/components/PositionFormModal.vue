<script setup>
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  item: { type: Object, default: null },
  departments: { type: Array, default: () => [] },
  positions: { type: Array, default: () => [] },
  salaryGrades: { type: Array, default: () => [] },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.item))
const title = computed(() => (isEdit.value ? 'Ubah jabatan' : 'Tambah jabatan'))

const form = reactive({
  department_id: '',
  code: '',
  name: '',
  description: '',
  job_grade: '',
  salary_grade_id: '',
  reports_to_position_id: '',
  is_managerial: false,
  max_incumbents: 1,
  requirements: '',
  sort_order: 0,
  is_active: true,
})

const local = reactive({})

const departmentOptions = computed(() =>
  props.departments.map((row) => ({
    value: String(row.id),
    label: `${'— '.repeat(Math.max(0, row.level - 1))}${row.name} (${row.code})`,
  })),
)

const salaryGradeOptions = computed(() =>
  props.salaryGrades.map((row) => ({ value: String(row.id), label: `${row.code} — ${row.name}` })),
)

const reportsOptions = computed(() =>
  props.positions
    .filter((row) => row.id !== props.item?.id)
    .map((row) => ({ value: String(row.id), label: `${row.code} — ${row.name}` })),
)

function reset() {
  const item = props.item
  form.department_id = item?.department_id ? String(item.department_id) : ''
  form.code = item?.code ?? ''
  form.name = item?.name ?? ''
  form.description = item?.description ?? ''
  form.job_grade = item?.job_grade ?? ''
  form.salary_grade_id = item?.salary_grade_id ? String(item.salary_grade_id) : ''
  form.reports_to_position_id = item?.reports_to_position_id ? String(item.reports_to_position_id) : ''
  form.is_managerial = item?.is_managerial ?? false
  form.max_incumbents = item?.max_incumbents ?? 1
  form.requirements = item?.requirements ?? ''
  form.sort_order = item?.sort_order ?? 0
  form.is_active = item?.is_active ?? true
  Object.keys(local).forEach((key) => delete local[key])
}

watch(
  () => [props.open, props.item],
  () => {
    if (props.open) reset()
  },
  { immediate: true },
)

const fieldError = (name) => local[name] || props.errors[name] || ''

function submit() {
  Object.keys(local).forEach((key) => delete local[key])
  if (!form.department_id) local.department_id = 'Bagian wajib dipilih.'
  if (!form.code.trim()) local.code = 'Kode wajib diisi.'
  if (!form.name.trim()) local.name = 'Nama jabatan wajib diisi.'
  if (Number(form.max_incumbents) < 1 || Number(form.max_incumbents) > 999) {
    local.max_incumbents = 'Jumlah incumbents harus 1–999.'
  }
  if (Object.keys(local).length) return

  emit('submit', {
    department_id: Number(form.department_id),
    code: form.code.trim().toUpperCase(),
    name: form.name.trim(),
    description: form.description.trim() || null,
    job_grade: form.job_grade.trim() || null,
    salary_grade_id: form.salary_grade_id ? Number(form.salary_grade_id) : null,
    reports_to_position_id: form.reports_to_position_id ? Number(form.reports_to_position_id) : null,
    is_managerial: form.is_managerial,
    max_incumbents: Number(form.max_incumbents) || 1,
    requirements: form.requirements.trim() || null,
    sort_order: Number(form.sort_order) || 0,
    is_active: form.is_active,
  })
}
</script>

<template>
  <UiModal :open="open" :title="title" size="lg" :closeable="!saving" @close="emit('close')">
    <form class="ui-form-grid" @submit.prevent="submit">
      <UiField class="ui-col-6" label="Bagian" required :error="fieldError('department_id')">
        <UiSelect
          v-model="form.department_id"
          :options="departmentOptions"
          placeholder="Pilih bagian"
          :disabled="isEdit"
        />
      </UiField>
      <UiField class="ui-col-6" label="Kode" required :error="fieldError('code')" hint="2–50 karakter, huruf besar/angka/garis bawah/tanda hubung.">
        <input v-model="form.code" class="ui-control" :disabled="isEdit" :class="{ 'is-invalid': fieldError('code') }" />
      </UiField>

      <UiField class="ui-col-12" label="Nama jabatan" required :error="fieldError('name')">
        <input v-model="form.name" class="ui-control" :class="{ 'is-invalid': fieldError('name') }" />
      </UiField>

      <UiField class="ui-col-4" label="Job grade" :error="fieldError('job_grade')">
        <input v-model="form.job_grade" class="ui-control" />
      </UiField>
      <UiField class="ui-col-4" label="Golongan gaji" :error="fieldError('salary_grade_id')">
        <UiSelect v-model="form.salary_grade_id" :options="salaryGradeOptions" placeholder="— Tanpa golongan —" />
      </UiField>
      <UiField class="ui-col-4" label="Atasan jabatan" :error="fieldError('reports_to_position_id')">
        <UiSelect v-model="form.reports_to_position_id" :options="reportsOptions" placeholder="— Tanpa atasan —" />
      </UiField>

      <UiField class="ui-col-3" label="Jumlah incumbents" :error="fieldError('max_incumbents')">
        <input v-model.number="form.max_incumbents" type="number" min="1" max="999" class="ui-control" />
      </UiField>
      <UiField class="ui-col-3" label="Urutan" :error="fieldError('sort_order')">
        <input v-model.number="form.sort_order" type="number" min="0" max="9999" class="ui-control" />
      </UiField>
      <div class="ui-col-6 dom-switches">
        <label class="dom-switch">
          <input v-model="form.is_managerial" type="checkbox" class="ui-switch" />
          <span>
            <span class="dom-switch__title">Jabatan manajerial</span>
            <span class="dom-switch__meta">Dipakai untuk penanda struktur, belum untuk perhitungan.</span>
          </span>
        </label>
        <label class="dom-switch">
          <input v-model="form.is_active" type="checkbox" class="ui-switch" />
          <span>
            <span class="dom-switch__title">Aktif</span>
            <span class="dom-switch__meta">Jabatan nonaktif tidak dipakai untuk penempatan baru.</span>
          </span>
        </label>
      </div>

      <UiField class="ui-col-12" label="Deskripsi" :error="fieldError('description')">
        <textarea v-model="form.description" class="ui-control ui-textarea" rows="2" />
      </UiField>
      <UiField class="ui-col-12" label="Persyaratan" :error="fieldError('requirements')">
        <textarea v-model="form.requirements" class="ui-control ui-textarea" rows="2" />
      </UiField>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">{{ isEdit ? 'Simpan perubahan' : 'Simpan jabatan' }}</UiButton>
    </template>
  </UiModal>
</template>
