<script setup>
import { computed } from 'vue'

import UiButton from './UiButton.vue'
import UiIcon from './UiIcon.vue'
import UiTooltip from './UiTooltip.vue'
import { usePermission } from '@/composables/usePermission'

const props = defineProps({
  resource: { type: String, default: '' },
  action: { type: String, default: 'create' },
  label: { type: String, default: '' },
  title: { type: String, default: '' },
  icon: { type: String, default: '' },
  variant: { type: String, default: 'primary' },
  size: { type: String, default: 'md' },
  iconOnly: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['click'])
const { can } = usePermission()

const allowed = computed(() => !props.resource || can(props.resource, props.action))
const reason = computed(() =>
  allowed.value ? '' : 'Anda tidak memiliki izin untuk aksi ini.',
)

function onClick(event) {
  if (!allowed.value || props.disabled) return
  emit('click', event)
}
</script>

<template>
  <UiTooltip :content="reason" :disabled="!reason">
    <!-- aria-disabled (bukan disabled) dipakai agar tooltip alasan tetap bisa
         muncul saat kursor diarahkan ke tombol. -->
    <UiButton
      :variant="variant"
      :size="size"
      :icon-only="iconOnly"
      :disabled="disabled"
      :title="title || label"
      :aria-label="title || label || undefined"
      :aria-disabled="allowed ? undefined : 'true'"
      @click="onClick"
    >
      <UiIcon v-if="icon" :name="icon" />
      <span v-if="label">{{ label }}</span>
    </UiButton>
  </UiTooltip>
</template>
