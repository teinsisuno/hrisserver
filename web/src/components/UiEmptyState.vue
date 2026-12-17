<script setup>
import UiIcon from './UiIcon.vue'

defineProps({
  icon: { type: String, default: 'bx-inbox' },
  title: { type: String, default: 'Belum ada data.' },
  description: { type: String, default: '' },
})
</script>

<template>
  <div class="ui-empty">
    <UiIcon :name="icon" size="26" />
    <div class="ui-empty__title">{{ title }}</div>
    <p v-if="description" class="ui-empty__desc">{{ description }}</p>
    <slot />
  </div>
</template>
