<script setup>
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  item: { type: Object, default: null },
  calendars: { type: Array, default: () => [] },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.item))
const title = computed(() => (isEdit.value ? 'Edit Kalender' : 'Tambah Kalender'))

// Urutan mengikuti aplikasi lama: Minggu lebih dulu.
const dayOptions = [
  { value: 7, label: 'Minggu' },
  { value: 1, label: 'Senin' },
  { value: 2, label: 'Selasa' },
  { value: 3, label: 'Rabu' },
  { value: 4, label: 'Kamis' },
  { value: 5, label: 'Jumat' },
  { value: 6, label: 'Sabtu' },
]

const dayTypeOptions = [
  { value: 'workday', label: 'Hari kerja' },
  { value: 'half_day', label: 'Setengah hari' },
  { value: 'off', label: 'Libur / weekend' },
]

const form = reactive({
  name: '',
  year: new Date().getFullYear(),
  day_types: {},
})

const local = reactive({})

function reset() {
  const off = new Set(props.item?.weekend_days ?? [7])
  const half = new Set(props.item?.half_day_days ?? [])
  form.name = props.item?.name ?? ''
  form.year = props.item?.year ?? new Date().getFullYear()
  form.day_types = Object.fromEntries(
    dayOptions.map((day) => [day.value, off.has(day.value) ? 'off' : half.has(day.value) ? 'half_day' : 'workday']),
  )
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
  const year = Number(form.year)
  if (!form.name.trim()) local.name = 'Nama kalender wajib diisi.'
  if (year < 2000 || year > 2100) {
    local.year = 'Tahun harus 2000–2100.'
  } else if (!isEdit.value && props.calendars.some((row) => Number(row.year) === year)) {
    local.year = 'Tahun ini sudah punya kalender.'
  }
  if (Object.keys(local).length) return

  const off = []
  const half = []
  for (const day of dayOptions) {
    const type = form.day_types[day.value]
    if (type === 'off') off.push(day.value)
    if (type === 'half_day') half.push(day.value)
  }

  emit('submit', {
    code: props.item?.code ?? `CAL-${year}`,
    name: form.name.trim(),
    year,
    description: props.item?.description ?? null,
    weekend_days: off.sort((a, b) => a - b),
    half_day_days: half.sort((a, b) => a - b),
    is_default: props.item?.is_default ?? false,
    is_active: true,
  })
}
</script>

<template>
  <UiModal :open="open" :title="title" size="md" :closeable="!saving" @close="emit('close')">
    <form class="ui-form-grid" @submit.prevent="submit">
      <UiField class="ui-col-12" label="Nama Kalender" required :error="fieldError('name')">
        <input
          v-model="form.name"
          name="name"
          class="ui-control"
          placeholder="Contoh: Kalender Kerja Utama 2026"
          :class="{ 'is-invalid': fieldError('name') }"
        />
      </UiField>

      <UiField class="ui-col-12" label="Tahun" required :error="fieldError('year') || fieldError('code')" hint="Satu tahun hanya boleh punya satu kalender.">
        <input
          v-model.number="form.year"
          name="year"
          type="number"
          min="2000"
          max="2100"
          class="ui-control"
          :disabled="isEdit"
          :class="{ 'is-invalid': fieldError('year') || fieldError('code') }"
        />
      </UiField>

      <UiField class="ui-col-12" label="Pola Hari Kerja" :error="fieldError('weekend_days') || fieldError('half_day_days')">
        <div class="dm-day-rows">
          <div v-for="day in dayOptions" :key="day.value" class="dm-day-row">
            <span class="dm-day-row__label">{{ day.label }}</span>
            <select v-model="form.day_types[day.value]" class="ui-control ui-control-sm ui-select">
              <option v-for="option in dayTypeOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </div>
        </div>
      </UiField>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">Simpan</UiButton>
    </template>
  </UiModal>
</template>
