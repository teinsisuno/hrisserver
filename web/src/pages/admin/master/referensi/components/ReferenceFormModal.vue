<script setup>
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  item: { type: Object, default: null },
  groups: { type: Array, default: () => [] },
  defaultGroup: { type: String, default: '' },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.item))
const title = computed(() => (isEdit.value ? 'Ubah referensi' : 'Tambah referensi'))

const colorOptions = [
  { value: 'neutral', label: 'Netral' },
  { value: 'primary', label: 'Utama' },
  { value: 'success', label: 'Sukses' },
  { value: 'warning', label: 'Peringatan' },
  { value: 'danger', label: 'Bahaya' },
  { value: 'info', label: 'Info' },
]

const form = reactive({
  group_code: '',
  code: '',
  label: '',
  description: '',
  color: 'neutral',
  sort_order: 0,
  is_active: true,
})

const local = reactive({})

const groupOptions = computed(() => props.groups.map((group) => ({ value: group.code, label: group.name })))

function reset() {
  form.group_code = props.item?.group_code ?? props.defaultGroup ?? ''
  form.code = props.item?.code ?? ''
  form.label = props.item?.label ?? ''
  form.description = props.item?.description ?? ''
  form.color = props.item?.color ?? 'neutral'
  form.sort_order = props.item?.sort_order ?? 0
  form.is_active = props.item?.is_active ?? true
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
  if (!form.group_code) local.group_code = 'Grup wajib dipilih.'
  if (!form.code.trim()) local.code = 'Kode wajib diisi.'
  if (!form.label.trim()) local.label = 'Label wajib diisi.'
  if (Object.keys(local).length) return

  emit('submit', {
    group_code: form.group_code,
    code: form.code.trim(),
    label: form.label.trim(),
    description: form.description.trim() || null,
    color: form.color,
    sort_order: Number(form.sort_order) || 0,
    is_active: form.is_active,
  })
}
</script>

<template>
  <UiModal :open="open" :title="title" size="lg" :closeable="!saving" @close="emit('close')">
    <form class="ui-form-grid" @submit.prevent="submit">
      <UiField class="ui-col-6" label="Grup" required :error="fieldError('group_code')">
        <UiSelect v-model="form.group_code" :options="groupOptions" placeholder="Pilih grup" :disabled="isEdit" />
      </UiField>
      <UiField class="ui-col-6" label="Kode" required :error="fieldError('code')" hint="Kode dipakai data lain; tidak dapat diubah setelah dibuat.">
        <input v-model="form.code" class="ui-control" :disabled="isEdit" :class="{ 'is-invalid': fieldError('code') }" />
      </UiField>

      <UiField class="ui-col-8" label="Label" required :error="fieldError('label')">
        <input v-model="form.label" class="ui-control" :class="{ 'is-invalid': fieldError('label') }" />
      </UiField>
      <UiField class="ui-col-4" label="Warna" :error="fieldError('color')">
        <UiSelect v-model="form.color" :options="colorOptions" />
      </UiField>

      <UiField class="ui-col-4" label="Urutan" :error="fieldError('sort_order')">
        <input v-model.number="form.sort_order" type="number" min="0" max="9999" class="ui-control" />
      </UiField>
      <div class="ui-col-8 dom-switches">
        <label class="dom-switch">
          <input v-model="form.is_active" type="checkbox" class="ui-switch" />
          <span>
            <span class="dom-switch__title">Aktif</span>
            <span class="dom-switch__meta">Item nonaktif tidak ditawarkan pada pilihan baru.</span>
          </span>
        </label>
      </div>

      <UiField class="ui-col-12" label="Deskripsi" :error="fieldError('description')">
        <textarea v-model="form.description" class="ui-control ui-textarea" rows="2" />
      </UiField>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">{{ isEdit ? 'Simpan perubahan' : 'Simpan referensi' }}</UiButton>
    </template>
  </UiModal>
</template>
