<script setup>
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  item: { type: Object, default: null },
  departments: { type: Array, default: () => [] },
  defaultParentId: { type: [String, Number], default: '' },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.item))
const title = computed(() => (isEdit.value ? 'Ubah bagian' : 'Tambah bagian'))

const form = reactive({
  parent_id: '',
  code: '',
  name: '',
  description: '',
  cost_center: '',
  sort_order: 0,
  is_active: true,
})

const local = reactive({})

const parentOptions = computed(() => {
  const blocked = new Set()
  if (props.item) {
    blocked.add(props.item.id)
    const prefix = props.item.path || `/${props.item.id}/`
    props.departments
      .filter((row) => (row.path || '').startsWith(prefix))
      .forEach((row) => blocked.add(row.id))
  }
  return props.departments
    .filter((row) => !blocked.has(row.id))
    .map((row) => ({
      value: String(row.id),
      label: `${'— '.repeat(Math.max(0, row.level - 1))}${row.name} (${row.code})`,
    }))
})

function reset() {
  const item = props.item
  form.parent_id = item?.parent_id ? String(item.parent_id) : item ? '' : String(props.defaultParentId || '')
  form.code = item?.code ?? ''
  form.name = item?.name ?? ''
  form.description = item?.description ?? ''
  form.cost_center = item?.cost_center ?? ''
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
  if (!form.code.trim()) local.code = 'Kode wajib diisi.'
  if (!form.name.trim()) local.name = 'Nama bagian wajib diisi.'
  if (Object.keys(local).length) return

  emit('submit', {
    parent_id: form.parent_id === '' ? null : Number(form.parent_id),
    code: form.code.trim().toUpperCase(),
    name: form.name.trim(),
    description: form.description.trim() || null,
    cost_center: form.cost_center.trim() || null,
    sort_order: Number(form.sort_order) || 0,
    is_active: form.is_active,
  })
}
</script>

<template>
  <UiModal :open="open" :title="title" size="lg" :closeable="!saving" @close="emit('close')">
    <form class="ui-form-grid" @submit.prevent="submit">
      <UiField class="ui-col-6" label="Kode" required :error="fieldError('code')" hint="2–50 karakter, huruf besar/angka/garis bawah/tanda hubung.">
        <input v-model="form.code" class="ui-control" :disabled="isEdit" :class="{ 'is-invalid': fieldError('code') }" />
      </UiField>
      <UiField class="ui-col-6" label="Nama bagian" required :error="fieldError('name')">
        <input v-model="form.name" class="ui-control" :class="{ 'is-invalid': fieldError('name') }" />
      </UiField>

      <UiField class="ui-col-6" label="Induk" :error="fieldError('parent_id')" hint="Kosongkan untuk bagian tingkat teratas.">
        <UiSelect v-model="form.parent_id" :options="parentOptions" placeholder="— Tanpa induk —" />
      </UiField>
      <UiField class="ui-col-3" label="Cost center" :error="fieldError('cost_center')">
        <input v-model="form.cost_center" class="ui-control" />
      </UiField>
      <UiField class="ui-col-3" label="Urutan" :error="fieldError('sort_order')">
        <input v-model.number="form.sort_order" type="number" min="0" max="9999" class="ui-control" />
      </UiField>

      <UiField class="ui-col-12" label="Deskripsi" :error="fieldError('description')">
        <textarea v-model="form.description" class="ui-control ui-textarea" rows="2" />
      </UiField>

      <div class="ui-col-12 dom-switches">
        <label class="dom-switch">
          <input v-model="form.is_active" type="checkbox" class="ui-switch" />
          <span>
            <span class="dom-switch__title">Aktif</span>
            <span class="dom-switch__meta">Bagian nonaktif tidak bisa dipilih sebagai induk baru.</span>
          </span>
        </label>
      </div>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">{{ isEdit ? 'Simpan perubahan' : 'Simpan bagian' }}</UiButton>
    </template>
  </UiModal>
</template>
