<script setup>
import { onBeforeUnmount, ref } from 'vue'

const props = defineProps({
  content: { type: String, default: '' },
  placement: { type: String, default: 'top' },
  delay: { type: Number, default: 300 },
  disabled: { type: Boolean, default: false },
})

const open = ref(false)
let timer = null

function show() {
  if (props.disabled || !props.content) return
  clearTimeout(timer)
  timer = window.setTimeout(() => {
    open.value = true
  }, props.delay)
}

function hide() {
  clearTimeout(timer)
  open.value = false
}

onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <span
    class="ui-tip-wrap"
    @mouseenter="show"
    @mouseleave="hide"
    @focusin="show"
    @focusout="hide"
    @keydown.esc="hide"
  >
    <slot />
    <span
      v-if="open && content"
      class="ui-tip"
      :class="`is-${placement}`"
      role="tooltip"
    >{{ content }}</span>
  </span>
</template>
