<script setup>
import { computed } from 'vue'

const props = defineProps({
  active: { type: Boolean, default: true },
  activeLabel: { type: String, default: 'Aktif' },
  inactiveLabel: { type: String, default: 'Nonaktif' },
})

const label = computed(() => (props.active ? props.activeLabel : props.inactiveLabel))
const variant = computed(() => (props.active ? 'success' : 'neutral'))
</script>

<template>
  <UiBadge :variant="variant">{{ label }}</UiBadge>
</template>
