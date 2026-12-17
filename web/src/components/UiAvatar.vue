<script setup>
import { computed } from 'vue'

import { initials } from '@/lib/format'

const props = defineProps({
  name: { type: String, default: '' },
  src: { type: String, default: '' },
  size: { type: String, default: 'md' },
})

const classes = computed(() => ['ui-avatar', props.size === 'lg' ? 'ui-avatar--lg' : ''])
const letters = computed(() => initials(props.name))
</script>

<template>
  <span :class="classes">
    <img v-if="src" :src="src" :alt="name" />
    <template v-else>{{ letters }}</template>
  </span>
</template>
