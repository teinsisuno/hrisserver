<script setup>
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  item: { type: Object, default: null },
  workBaseId: { type: [String, Number], default: '' },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.item))
const title = computed(() => (isEdit.value ? 'Ubah titik absen' : 'Tambah titik absen'))

const form = reactive({
  name: '',
  latitude: '',
  longitude: '',
  radius_meters: 100,
  is_primary: false,
  is_active: true,
})

const local = reactive({})

function reset() {
  form.name = props.item?.name ?? ''
  form.latitude = props.item?.latitude ?? ''
  form.longitude = props.item?.longitude ?? ''
  form.radius_meters = props.item?.radius_meters ?? 100
  form.is_primary = props.item?.is_primary ?? false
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

watch(
  () => form.is_active,
  (active) => {
    if (!active) form.is_primary = false
  },
)

const fieldError = (name) => local[name] || props.errors[name] || ''

function submit() {
  Object.keys(local).forEach((key) => delete local[key])
  if (!form.name.trim()) local.name = 'Nama titik wajib diisi.'
  const hasLat = String(form.latitude).trim() !== ''
  const hasLng = String(form.longitude).trim() !== ''
  if (hasLat !== hasLng) {
    local.latitude = 'Lintang dan bujur harus diisi bersama.'
    local.longitude = 'Lintang dan bujur harus diisi bersama.'
  }
  if (hasLat && (Number(form.latitude) < -90 || Number(form.latitude) > 90)) {
    local.latitude = 'Lintang harus antara -90 dan 90.'
  }
  if (hasLng && (Number(form.longitude) < -180 || Number(form.longitude) > 180)) {
    local.longitude = 'Bujur harus antara -180 dan 180.'
  }
  if (Object.keys(local).length) return

  emit('submit', {
    name: form.name.trim(),
    latitude: hasLat ? Number(form.latitude) : null,
    longitude: hasLng ? Number(form.longitude) : null,
    radius_meters: Number(form.radius_meters) || 100,
    is_primary: form.is_primary,
    is_active: form.is_active,
  })
}
</script>

<template>
  <UiModal :open="open" :title="title" size="lg" :closeable="!saving" @close="emit('close')">
    <form class="ui-form-grid" @submit.prevent="submit">
      <UiField class="ui-col-6" label="Nama titik" required :error="fieldError('name')" hint="Contoh: Gerbang Utama.">
        <input v-model="form.name" class="ui-control" :class="{ 'is-invalid': fieldError('name') }" />
      </UiField>
      <UiField class="ui-col-3" label="Radius (meter)" :error="fieldError('radius_meters')">
        <input v-model.number="form.radius_meters" type="number" min="10" max="5000" class="ui-control" />
      </UiField>
      <UiField class="ui-col-3" label="Urutan" hint="Titik utama tampil lebih dulu.">
        <div class="dom-static">{{ form.is_primary ? 'Titik utama' : 'Titik biasa' }}</div>
      </UiField>

      <UiField class="ui-col-6" label="Lintang" :error="fieldError('latitude')" hint="Contoh: -6.8366">
        <input v-model="form.latitude" type="number" step="0.0000001" class="ui-control" :class="{ 'is-invalid': fieldError('latitude') }" />
      </UiField>
      <UiField class="ui-col-6" label="Bujur" :error="fieldError('longitude')" hint="Contoh: 108.2274">
        <input v-model="form.longitude" type="number" step="0.0000001" class="ui-control" :class="{ 'is-invalid': fieldError('longitude') }" />
      </UiField>

      <div class="ui-col-12 dom-switches">
        <label class="dom-switch">
          <input v-model="form.is_active" type="checkbox" class="ui-switch" />
          <span>
            <span class="dom-switch__title">Aktif</span>
            <span class="dom-switch__meta">Titik nonaktif tidak dipakai untuk absensi.</span>
          </span>
        </label>
        <label class="dom-switch" :class="{ 'is-disabled': !form.is_active }">
          <input v-model="form.is_primary" type="checkbox" class="ui-switch" :disabled="!form.is_active" />
          <span>
            <span class="dom-switch__title">Titik utama</span>
            <span class="dom-switch__meta">Satu titik utama per work base.</span>
          </span>
        </label>
      </div>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">{{ isEdit ? 'Simpan perubahan' : 'Simpan titik' }}</UiButton>
    </template>
  </UiModal>
</template>
