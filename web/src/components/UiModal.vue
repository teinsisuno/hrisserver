<script setup>
// Modal bersama: scrim + panel tengah, tutup lewat Esc/backdrop.
// Markup memakai kelas design system (.ui-modal*), bukan gaya lokal.
import { onBeforeUnmount, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  size: { type: String, default: 'md' },
  closeable: { type: Boolean, default: true },
})

const emit = defineEmits(['close'])

function close() {
  if (props.closeable) emit('close')
}

function onKeydown(event) {
  if (event.key === 'Escape') close()
}

function bind(open) {
  if (open) {
    document.addEventListener('keydown', onKeydown)
    document.body.style.overflow = 'hidden'
    return
  }
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
}

watch(() => props.open, bind, { immediate: true })

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="ui-scrim ui-modal-scrim is-open" @click="close" />
    <div
      class="ui-modal"
      :class="[`ui-modal--${size}`, { 'is-open': open }]"
      role="dialog"
      aria-modal="true"
      :aria-hidden="open ? 'false' : 'true'"
    >
      <div class="ui-modal__head">
        <h2 class="ui-modal__title">{{ title }}</h2>
        <p v-if="description" class="ui-page-sub">{{ description }}</p>
      </div>
      <div class="ui-modal__body">
        <slot />
      </div>
      <div v-if="$slots.footer" class="ui-modal__foot">
        <slot name="footer" />
      </div>
    </div>
  </Teleport>
</template>
