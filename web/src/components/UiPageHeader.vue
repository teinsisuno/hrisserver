<script setup>
defineProps({
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' },
})
</script>

<template>
  <div class="ui-page-head">
    <div>
      <h1 class="ui-page-title">
        {{ title }}
        <slot name="badge" />
      </h1>
      <p v-if="subtitle" class="ui-page-sub">{{ subtitle }}</p>
    </div>
    <div v-if="$slots.actions" class="ui-toolbar">
      <slot name="actions" />
    </div>
  </div>
</template>
