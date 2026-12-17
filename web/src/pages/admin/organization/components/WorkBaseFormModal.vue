<script setup>
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  item: { type: Object, default: null },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.item))
const title = computed(() => (isEdit.value ? 'Ubah work base' : 'Tambah work base'))

const typeOptions = [
  { value: 'plant', label: 'Pabrik' },
  { value: 'office', label: 'Kantor' },
  { value: 'warehouse', label: 'Gudang' },
  { value: 'client', label: 'Lokasi klien' },
  { value: 'other', label: 'Lainnya' },
]

const form = reactive({
  code: '',
  name: '',
  type: 'plant',
  address: '',
  timezone: 'Asia/Jakarta',
  is_primary: false,
  is_active: true,
  sort_order: 0,
})

const local = reactive({})

function reset() {
  const item = props.item
  form.code = item?.code ?? ''
  form.name = item?.name ?? ''
  form.type = item?.type ?? 'plant'
  form.address = item?.address ?? ''
  form.timezone = item?.timezone ?? 'Asia/Jakarta'
  form.is_primary = item?.is_primary ?? false
  form.is_active = item?.is_active ?? true
  form.sort_order = item?.sort_order ?? 0
  Object.keys(local).forEach((key) => delete local[key])
}

watch(
  () => [props.open, props.item],
  () => {
    if (props.open) reset()
  },
  { immediate: true },
)

watch(
  () => form.is_active,
  (active) => {
    if (!active) form.is_primary = false
  },
)

const fieldError = (name) => local[name] || props.errors[name] || ''

function submit() {
  Object.keys(local).forEach((key) => delete local[key])
  if (!form.code.trim()) local.code = 'Kode wajib diisi.'
  if (!form.name.trim()) local.name = 'Nama wajib diisi.'
  if (Object.keys(local).length) return

  emit('submit', {
    code: form.code.trim().toUpperCase(),
    name: form.name.trim(),
    type: form.type,
    address: form.address.trim() || null,
    timezone: form.timezone.trim() || 'Asia/Jakarta',
    is_primary: form.is_primary,
    is_active: form.is_active,
    sort_order: Number(form.sort_order) || 0,
  })
}
</script>

<template>
  <UiModal :open="open" :title="title" size="lg" :closeable="!saving" @close="emit('close')">
    <form class="ui-form-grid" @submit.prevent="submit">
      <UiField class="ui-col-6" label="Kode" required :error="fieldError('code')" hint="2–20 karakter, huruf besar/angka/tanda hubung.">
        <input v-model="form.code" name="code" class="ui-control" :disabled="isEdit" :class="{ 'is-invalid': fieldError('code') }" />
      </UiField>
      <UiField class="ui-col-6" label="Nama" required :error="fieldError('name')">
        <input v-model="form.name" name="name" class="ui-control" :class="{ 'is-invalid': fieldError('name') }" />
      </UiField>

      <UiField class="ui-col-6" label="Tipe" :error="fieldError('type')">
        <UiSelect v-model="form.type" name="type" :options="typeOptions" />
      </UiField>
      <UiField class="ui-col-6" label="Zona waktu" :error="fieldError('timezone')" hint="Contoh: Asia/Jakarta.">
        <input v-model="form.timezone" name="timezone" class="ui-control" :class="{ 'is-invalid': fieldError('timezone') }" />
      </UiField>

      <UiField class="ui-col-12" label="Alamat" :error="fieldError('address')">
        <textarea v-model="form.address" name="address" class="ui-control ui-textarea" rows="2" />
      </UiField>

      <UiField class="ui-col-4" label="Urutan" :error="fieldError('sort_order')">
        <input v-model.number="form.sort_order" name="sort_order" type="number" min="0" max="9999" class="ui-control" />
      </UiField>

      <div class="ui-col-8 dom-switches">
        <label class="dom-switch">
          <input v-model="form.is_active" type="checkbox" class="ui-switch" />
          <span>
            <span class="dom-switch__title">Aktif</span>
            <span class="dom-switch__meta">Work base nonaktif tidak muncul di pemilih data.</span>
          </span>
        </label>
        <label class="dom-switch" :class="{ 'is-disabled': !form.is_active }">
          <input v-model="form.is_primary" type="checkbox" class="ui-switch" :disabled="!form.is_active" />
          <span>
            <span class="dom-switch__title">Work base utama</span>
            <span class="dom-switch__meta">Hanya satu work base utama per cabang.</span>
          </span>
        </label>
      </div>
      <span v-if="fieldError('is_primary') || fieldError('is_active')" class="ui-error ui-col-12">
        {{ fieldError('is_primary') || fieldError('is_active') }}
      </span>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">{{ isEdit ? 'Simpan perubahan' : 'Simpan work base' }}</UiButton>
    </template>
  </UiModal>
</template>

