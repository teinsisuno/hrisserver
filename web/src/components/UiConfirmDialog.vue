<script setup>
// Dialog konfirmasi untuk aksi merusak (hapus). Dipakai bersama halaman IAM.
import UiButton from './UiButton.vue'
import UiModal from './UiModal.vue'

defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: 'Hapus data ini?' },
  message: { type: String, default: '' },
  confirmLabel: { type: String, default: 'Hapus' },
  cancelLabel: { type: String, default: 'Batal' },
  danger: { type: Boolean, default: true },
  loading: { type: Boolean, default: false },
})

const emit = defineEmits(['confirm', 'close'])
</script>

<template>
  <UiModal :open="open" :title="title" :closeable="!loading" @close="emit('close')">
    <p class="ui-text">{{ message }}</p>
    <template #footer>
      <UiButton variant="secondary" :disabled="loading" @click="emit('close')">
        {{ cancelLabel }}
      </UiButton>
      <UiButton
        :variant="danger ? 'danger' : 'primary'"
        :loading="loading"
        @click="emit('confirm')"
      >
        {{ confirmLabel }}
      </UiButton>
    </template>
  </UiModal>
</template>
