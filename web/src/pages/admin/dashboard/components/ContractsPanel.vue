<script setup>
import { formatDateShort } from '@/lib/format'

const props = defineProps({
  items: { type: Array, default: () => [] },
})

function variant(days) {
  if (days <= 7) return 'danger'
  if (days <= 30) return 'warning'
  return 'neutral'
}

function initials(name) {
  return String(name || '?')
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join('')
}

const shown = props.items
</script>

<template>
  <div v-if="!items.length" class="ui-empty" style="padding: 24px">
    <i class="bx bx-file" style="font-size: 26px" aria-hidden="true" />
    <div class="ui-empty__title">Tidak ada kontrak 30 hari ke depan.</div>
  </div>

  <div v-else class="side-list">
    <div v-for="item in shown" :key="item.id" class="side-list__item">
      <span class="side-list__avatar">{{ initials(item.employee_name) }}</span>
      <div class="side-list__body">
        <div class="side-list__title">{{ item.employee_name }}</div>
        <div class="side-list__meta">{{ item.department }} · {{ item.contract_type }}</div>
        <div class="side-list__date">{{ formatDateShort(item.end_date) }}</div>
      </div>
      <UiBadge :variant="variant(item.days_left)">{{ item.days_left }}h</UiBadge>
    </div>
  </div>
</template>
