<script setup>
// Pita tab bersama. Dua mode:
//   - v-model          → tab konten di dalam halaman;
//   - query="tab"      → tab yang hidup di URL (bisa ditautkan/di-refresh).
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const props = defineProps({
  tabs: { type: Array, default: () => [] },
  modelValue: { type: [String, Number, null], default: null },
  query: { type: String, default: '' },
  variant: { type: String, default: 'default' },
  ariaLabel: { type: String, default: 'Tab halaman' },
})

const emit = defineEmits(['update:modelValue'])
const route = useRoute()
const router = useRouter()

const queryValue = computed(() => {
  const raw = route.query[props.query]
  return Array.isArray(raw) ? raw[0] : raw
})

const active = computed(() => {
  const value = props.query ? queryValue.value : props.modelValue
  if (value != null && props.tabs.some((tab) => String(tab.key) === String(value))) {
    return String(value)
  }
  return props.tabs[0] ? String(props.tabs[0].key) : ''
})

function select(tab) {
  if (tab.disabled) return
  if (props.query) {
    if (String(queryValue.value ?? '') === String(tab.key)) return
    router.replace({ query: { ...route.query, [props.query]: String(tab.key) } })
    return
  }
  emit('update:modelValue', tab.key)
}
</script>

<template>
  <div v-if="tabs.length" class="ui-tabs" :class="{ 'ui-tabs--strip': variant === 'strip' }" role="tablist" :aria-label="ariaLabel">
    <button
      v-for="tab in tabs"
      :key="tab.key"
      type="button"
      class="ui-tab"
      role="tab"
      :aria-selected="String(tab.key) === active"
      :disabled="tab.disabled"
      @click="select(tab)"
    >
      <UiIcon v-if="tab.icon" :name="tab.icon" />
      <span>{{ tab.label }}</span>
      <span v-if="tab.count != null" class="ui-tab__count">{{ tab.count }}</span>
    </button>
  </div>
</template>
