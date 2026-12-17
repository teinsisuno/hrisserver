<script setup>
import { computed, ref } from 'vue'

import UiIcon from './UiIcon.vue'

const props = defineProps({
  variant: { type: String, default: 'info' },
  title: { type: String, default: '' },
  dismissible: { type: Boolean, default: false },
})

const visible = ref(true)

const icons = {
  info: 'bx-info-circle',
  success: 'bx-check-circle',
  warning: 'bx-error',
  danger: 'bx-error-circle',
}

const classes = computed(() => ['ui-alert', `ui-alert--${props.variant}`])
</script>

<template>
  <div v-if="visible" :class="classes" role="alert">
    <UiIcon :name="icons[variant] || icons.info" />
    <div>
      <div v-if="title" class="ui-alert__title">{{ title }}</div>
      <slot />
    </div>
    <button
      v-if="dismissible"
      type="button"
      class="ui-row-action"
      aria-label="Tutup"
      @click="visible = false"
    >
      <UiIcon name="bx-x" />
    </button>
  </div>
</template>
