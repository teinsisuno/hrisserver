<script setup>
import { computed } from 'vue'

const props = defineProps({
  variant: { type: String, default: 'neutral' },
  plain: { type: Boolean, default: false },
})

const classes = computed(() => [
  'ui-badge',
  `ui-badge-${props.variant}`,
  { 'is-plain': props.plain },
])
</script>

<template>
  <span :class="classes"><slot /></span>
</template>
