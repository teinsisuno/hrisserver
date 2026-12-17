<script setup>
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  item: { type: Object, default: null },
  calendar: { type: Object, default: null },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.item?.id))
const title = computed(() => (isEdit.value ? 'Edit Hari Libur' : 'Tambah Hari Libur'))

const typeOptions = [
  { value: 'nasional', label: 'Libur Nasional' },
  { value: 'cuti_bersama', label: 'Cuti Bersama' },
  { value: 'perusahaan', label: 'Libur Perusahaan' },
]

const form = reactive({
  date: '',
  name: '',
  type: 'nasional',
  description: '',
})

const local = reactive({})

function reset() {
  form.date = props.item?.date ?? (props.calendar ? `${props.calendar.year}-01-01` : '')
  form.name = props.item?.name ?? ''
  form.type = props.item?.type ?? 'nasional'
  form.description = props.item?.description ?? ''
  Object.keys(local).forEach((key) => delete local[key])
}

watch(
  () => [props.open, props.item, props.calendar],
  () => {
    if (props.open) reset()
  },
  { immediate: true },
)

const fieldError = (name) => local[name] || props.errors[name] || ''

function submit() {
  Object.keys(local).forEach((key) => delete local[key])
  if (!form.date) local.date = 'Tanggal wajib diisi.'
  if (!form.name.trim()) local.name = 'Nama hari libur wajib diisi.'
  if (Object.keys(local).length) return

  emit('submit', {
    date: form.date,
    name: form.name.trim(),
    type: form.type,
    description: form.description.trim() || null,
    is_national_holiday: form.type === 'nasional',
    is_company_holiday: form.type === 'perusahaan',
    is_active: true,
  })
}
</script>

<template>
  <UiModal :open="open" :title="title" size="md" :closeable="!saving" @close="emit('close')">
    <form class="ui-form-grid" @submit.prevent="submit">
      <UiField class="ui-col-12" label="Tanggal Libur" required :error="fieldError('date')">
        <input v-model="form.date" type="date" class="ui-control" :class="{ 'is-invalid': fieldError('date') }" />
      </UiField>

      <UiField class="ui-col-12" label="Nama Hari Libur" required :error="fieldError('name')">
        <input
          v-model="form.name"
          class="ui-control"
          placeholder="Contoh: Tahun Baru Imlek"
          :class="{ 'is-invalid': fieldError('name') }"
        />
      </UiField>

      <UiField class="ui-col-12" label="Tipe Hari Libur" :error="fieldError('type')">
        <UiSelect v-model="form.type" :options="typeOptions" />
      </UiField>

      <UiField class="ui-col-12" label="Deskripsi/Keterangan" :error="fieldError('description')">
        <textarea v-model="form.description" class="ui-control ui-textarea" rows="2" placeholder="Keterangan singkat" />
      </UiField>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">Simpan</UiButton>
    </template>
  </UiModal>
</template>
