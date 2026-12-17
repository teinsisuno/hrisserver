<script setup>
// Input berkas dengan validasi awal di peramban. Unggahan tetap dilakukan
// halaman lewat api.upload; komponen ini hanya memilih dan menampilkan berkas.
import { computed, ref } from 'vue'

const props = defineProps({
  modelValue: { type: Object, default: null },
  accept: { type: String, default: '' },
  maxSize: { type: Number, default: 0 },
  disabled: { type: Boolean, default: false },
  hint: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue', 'error'])
const input = ref(null)
const error = ref('')

const fileName = computed(() => props.modelValue?.name ?? '')
const sizeLabel = computed(() => {
  const size = props.modelValue?.size ?? 0
  if (!size) return ''
  if (size >= 1024 * 1024) return `${(size / (1024 * 1024)).toFixed(1)} MB`
  return `${Math.round(size / 1024)} KB`
})

function open() {
  if (props.disabled) return
  input.value?.click()
}

function onChange(event) {
  error.value = ''
  const file = event.target.files?.[0] ?? null
  event.target.value = ''
  if (!file) return
  if (props.maxSize && file.size > props.maxSize) {
    error.value = `Ukuran berkas melebihi ${(props.maxSize / (1024 * 1024)).toFixed(0)} MB.`
    emit('error', error.value)
    return
  }
  emit('update:modelValue', file)
}

function clear() {
  error.value = ''
  emit('update:modelValue', null)
}
</script>

<template>
  <div class="ui-file">
    <input ref="input" type="file" class="ui-file__input" :accept="accept" :disabled="disabled" @change="onChange" />
    <div class="ui-file__row">
      <UiButton variant="secondary" size="sm" :disabled="disabled" @click="open">
        <UiIcon name="bx-upload" />
        <span>Pilih berkas</span>
      </UiButton>
      <span v-if="fileName" class="ui-file__name">{{ fileName }}</span>
      <span v-if="sizeLabel" class="ui-hint">{{ sizeLabel }}</span>
      <UiButton v-if="fileName" variant="ghost" size="sm" :disabled="disabled" @click="clear">Hapus pilihan</UiButton>
    </div>
    <span v-if="error" class="ui-error">{{ error }}</span>
    <span v-else-if="hint" class="ui-hint">{{ hint }}</span>
  </div>
</template>
