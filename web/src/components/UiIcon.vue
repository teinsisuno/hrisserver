<script setup>
import { computed } from 'vue'

const props = defineProps({
  name: { type: String, required: true },
  size: { type: [String, Number], default: null },
  spin: { type: Boolean, default: false },
})

const classes = computed(() => [
  'bx',
  props.name.startsWith('bx-') ? props.name : `bx-${props.name}`,
  { 'bx-spin': props.spin },
])

const style = computed(() => {
  if (props.size === null) return null
  return { fontSize: typeof props.size === 'number' ? `${props.size}px` : props.size }
})
</script>

<template>
  <i :class="classes" :style="style" aria-hidden="true" />
</template>
