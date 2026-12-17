<script setup>
defineProps({
  label: { type: String, default: '' },
  required: { type: Boolean, default: false },
  hint: { type: String, default: '' },
  error: { type: String, default: '' },
})
</script>

<template>
  <label class="ui-field">
    <span v-if="label" class="ui-label" :class="{ 'ui-label-required': required }">{{ label }}</span>
    <slot />
    <span v-if="error" class="ui-error">{{ error }}</span>
    <span v-else-if="hint" class="ui-hint">{{ hint }}</span>
  </label>
</template>
