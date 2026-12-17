<script setup>
// Form role: kode, nama, ruang kerja, dan penanda izin penuh (wildcard).
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  role: { type: Object, default: null },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.role))
const title = computed(() => (isEdit.value ? 'Ubah role' : 'Tambah role'))

const form = reactive({
  code: '',
  name: '',
  engines: ['core'],
  all_permissions: false,
})

const local = reactive({})

const ENGINE_LABEL = { core: 'Core (admin)', supervisor: 'Supervisor (audit)' }

function reset() {
  const role = props.role
  form.code = role?.code ?? ''
  form.name = role?.name ?? ''
  form.engines = [...(role?.engine_access ?? ['core'])]
  form.all_permissions = role?.all_permissions ?? false
  Object.keys(local).forEach((key) => delete local[key])
}

watch(
  () => [props.open, props.role],
  () => {
    if (props.open) reset()
  },
  { immediate: true },
)

function toggleEngine(engine) {
  const index = form.engines.indexOf(engine)
  if (index >= 0) form.engines.splice(index, 1)
  else form.engines.push(engine)
}

function submit() {
  Object.keys(local).forEach((key) => delete local[key])
  if (!isEdit.value && !/^[a-z][a-z0-9_.]{1,49}$/.test(form.code.trim())) {
    local.code = 'Kode: huruf kecil/angka/titik/garis bawah, diawali huruf.'
  }
  if (!form.name.trim()) local.name = 'Nama role wajib diisi.'
  if (form.engines.length === 0) local.engines = 'Pilih minimal satu ruang kerja.'
  if (Object.keys(local).length > 0) return

  const payload = {
    name: form.name.trim(),
    engine_access: [...form.engines],
    all_permissions: form.all_permissions,
  }
  if (!isEdit.value) payload.code = form.code.trim()
  emit('submit', payload)
}

const fieldError = (name) => local[name] || props.errors[name] || ''
</script>

<template>
  <UiModal :open="open" :title="title" :closeable="!saving" @close="emit('close')">
    <form class="iam-form" @submit.prevent="submit">
      <div class="ui-form-grid">
        <label class="ui-field ui-col-6">
          <span class="ui-label" :class="{ 'ui-label-required': !isEdit }">Kode</span>
          <input
            v-model="form.code"
            class="ui-control ui-mono"
            :class="{ 'is-invalid': fieldError('code') }"
            :disabled="isEdit"
            placeholder="mis. hrmanager"
            autocomplete="off"
          />
          <span v-if="fieldError('code')" class="ui-error">{{ fieldError('code') }}</span>
          <span v-else class="ui-hint">Kode tidak dapat diubah setelah role dibuat.</span>
        </label>

        <label class="ui-field ui-col-6">
          <span class="ui-label ui-label-required">Nama</span>
          <input
            v-model="form.name"
            class="ui-control"
            :class="{ 'is-invalid': fieldError('name') }"
            placeholder="mis. HR Manager"
            autocomplete="off"
          />
          <span v-if="fieldError('name')" class="ui-error">{{ fieldError('name') }}</span>
        </label>
      </div>

      <div class="ui-field">
        <span class="ui-label">Ruang kerja</span>
        <div class="iam-checks">
          <label v-for="engine in ['core', 'supervisor']" :key="engine" class="iam-check">
            <input
              type="checkbox"
              class="ui-checkbox"
              :checked="form.engines.includes(engine)"
              :disabled="isEdit && role?.is_system"
              @change="toggleEngine(engine)"
            />
            <span class="iam-check__body">
              <span class="iam-check__title">{{ ENGINE_LABEL[engine] }}</span>
              <span class="iam-check__meta">{{ engine }}</span>
            </span>
          </label>
        </div>
        <span v-if="fieldError('engines') || fieldError('engine_access')" class="ui-error">
          {{ fieldError('engines') || fieldError('engine_access') }}
        </span>
        <span v-else-if="isEdit && role?.is_system" class="ui-hint">
          Ruang kerja role sistem tidak dapat diubah.
        </span>
      </div>

      <label class="iam-switch-row">
        <input v-model="form.all_permissions" type="checkbox" class="ui-switch" />
        <span>
          <span class="iam-check__title">Izin penuh (wildcard)</span>
          <span class="iam-check__meta">
            Role ini otomatis punya semua izin, termasuk modul yang belum dibuat. Centang matriks
            di bawah hanya menjadi tampilan.
          </span>
        </span>
      </label>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">
        {{ isEdit ? 'Simpan perubahan' : 'Simpan role' }}
      </UiButton>
    </template>
  </UiModal>
</template>

