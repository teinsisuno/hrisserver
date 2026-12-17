<script setup>
import { computed, useSlots } from 'vue'

const props = defineProps({
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  flush: { type: Boolean, default: false },
})

const slots = useSlots()
const hasHeader = computed(
  () => Boolean(props.title || props.description || slots.title || slots.actions),
)
</script>

<template>
  <section class="ui-card" :class="{ 'ui-card-flush': flush }">
    <header v-if="hasHeader" class="ui-card-head">
      <div>
        <div class="ui-card-head__title">
          <slot name="title">{{ title }}</slot>
        </div>
        <p v-if="description" class="ui-card-head__desc">{{ description }}</p>
      </div>
      <div v-if="$slots.actions">
        <slot name="actions" />
      </div>
    </header>
    <slot />
  </section>
</template>
