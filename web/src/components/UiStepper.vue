<script setup>
// Langkah wizard sederhana: nomor, judul, dan keadaan (selesai/aktif/belum).
const props = defineProps({
  steps: { type: Array, default: () => [] },
  modelValue: { type: [String, Number], default: 0 },
  clickable: { type: Boolean, default: true },
})

const emit = defineEmits(['update:modelValue'])

function indexOf(step, index) {
  return step.key ?? index
}

function state(step, index) {
  const current = props.steps.findIndex((item, position) => String(indexOf(item, position)) === String(props.modelValue))
  const position = index
  if (position === current) return 'is-active'
  return position < current ? 'is-done' : ''
}

function select(step, index) {
  if (!props.clickable) return
  emit('update:modelValue', indexOf(step, index))
}
</script>

<template>
  <ol class="ui-stepper">
    <li
      v-for="(step, index) in steps"
      :key="step.key ?? index"
      class="ui-step"
      :class="state(step, index)"
    >
      <button type="button" class="ui-step__button" :disabled="!clickable" @click="select(step, index)">
        <span class="ui-step__mark">
          <UiIcon v-if="state(step, index) === 'is-done'" name="bx-check" />
          <span v-else>{{ index + 1 }}</span>
        </span>
        <span class="ui-step__text">
          <span class="ui-step__title">{{ step.label }}</span>
          <span v-if="step.description" class="ui-step__desc">{{ step.description }}</span>
        </span>
      </button>
    </li>
  </ol>
</template>
