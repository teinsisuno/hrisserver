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
const title = computed(() => (isEdit.value ? 'Ubah golongan gaji' : 'Tambah golongan gaji'))

const form = reactive({
  code: '',
  name: '',
  min_salary: 0,
  max_salary: 0,
  description: '',
  sort_order: 0,
  is_active: true,
})

const local = reactive({})

function reset() {
  form.code = props.item?.code ?? ''
  form.name = props.item?.name ?? ''
  form.min_salary = Number(props.item?.min_salary ?? 0)
  form.max_salary = Number(props.item?.max_salary ?? 0)
  form.description = props.item?.description ?? ''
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
  if (!form.code.trim()) local.code = 'Kode wajib diisi.'
  if (!form.name.trim()) local.name = 'Nama golongan wajib diisi.'
  if (Number(form.min_salary) < 0) local.min_salary = 'Gaji minimum tidak boleh negatif.'
  if (Number(form.max_salary) < Number(form.min_salary)) {
    local.max_salary = 'Gaji maksimum harus lebih besar atau sama dengan minimum.'
  }
  if (Object.keys(local).length) return

  emit('submit', {
    code: form.code.trim().toUpperCase(),
    name: form.name.trim(),
    min_salary: Number(form.min_salary) || 0,
    max_salary: Number(form.max_salary) || 0,
    description: form.description.trim() || null,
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
      <UiField class="ui-col-6" label="Nama golongan" required :error="fieldError('name')">
        <input v-model="form.name" class="ui-control" :class="{ 'is-invalid': fieldError('name') }" />
      </UiField>

      <UiField class="ui-col-6" label="Gaji minimum" required :error="fieldError('min_salary')" hint="Rupiah, tanpa titik pemisah.">
        <input v-model.number="form.min_salary" type="number" min="0" step="1000" class="ui-control" />
      </UiField>
      <UiField class="ui-col-6" label="Gaji maksimum" required :error="fieldError('max_salary')">
        <input v-model.number="form.max_salary" type="number" min="0" step="1000" class="ui-control" />
      </UiField>

      <UiField class="ui-col-4" label="Urutan" :error="fieldError('sort_order')">
        <input v-model.number="form.sort_order" type="number" min="0" max="9999" class="ui-control" />
      </UiField>
      <div class="ui-col-8 dom-switches">
        <label class="dom-switch">
          <input v-model="form.is_active" type="checkbox" class="ui-switch" />
          <span>
            <span class="dom-switch__title">Aktif</span>
            <span class="dom-switch__meta">Golongan nonaktif tidak bisa dipilih untuk jabatan baru.</span>
          </span>
        </label>
      </div>

      <UiField class="ui-col-12" label="Deskripsi" :error="fieldError('description')">
        <textarea v-model="form.description" class="ui-control ui-textarea" rows="2" />
      </UiField>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">{{ isEdit ? 'Simpan perubahan' : 'Simpan golongan' }}</UiButton>
    </template>
  </UiModal>
</template>
