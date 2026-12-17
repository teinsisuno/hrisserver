<script setup>
import { computed } from 'vue'

import UiIcon from './UiIcon.vue'

const props = defineProps({
  variant: { type: String, default: 'primary' },
  size: { type: String, default: 'md' },
  type: { type: String, default: 'button' },
  loading: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
  block: { type: Boolean, default: false },
  iconOnly: { type: Boolean, default: false },
})

defineEmits(['click'])

const classes = computed(() => [
  'ui-btn',
  `ui-btn-${props.variant}`,
  props.size === 'sm' ? 'ui-btn-sm' : props.size === 'lg' ? 'ui-btn-lg' : '',
  {
    'ui-btn-icon': props.iconOnly,
    'is-block': props.block,
  },
])
</script>

<template>
  <button
    :type="type"
    :class="classes"
    :disabled="disabled || loading"
    :style="block ? { width: '100%' } : null"
    @click="$emit('click', $event)"
  >
    <UiIcon v-if="loading" name="bx-loader-alt" spin />
    <slot v-else />
  </button>
</template>
