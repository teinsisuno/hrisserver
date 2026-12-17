<script setup>
import { initials } from '@/lib/format'

defineProps({
  items: { type: Array, default: () => [] },
})

const columns = [
  { key: 'user_name', label: 'User', width: 220 },
  { key: 'action', label: 'Aksi', width: 110 },
  { key: 'module', label: 'Detail' },
  { key: 'created_at', label: 'Waktu', width: 160, align: 'num' },
]

function actionVariant(action) {
  switch (String(action || '').toLowerCase()) {
    case 'create':
    case 'created':
    case 'store':
      return 'success'
    case 'update':
    case 'updated':
    case 'edit':
      return 'warning'
    case 'delete':
    case 'deleted':
    case 'destroy':
      return 'danger'
    default:
      return 'neutral'
  }
}
</script>

<template>
  <UiDataTable :columns="columns" :rows="items" row-key="id" empty-text="Belum ada aktivitas.">
    <template #cell:user_name="{ row }">
      <div class="cell-user">
        <span class="side-list__avatar">{{ initials(row.user_name) }}</span>
        <span class="cell-strong">{{ row.user_name }}</span>
      </div>
    </template>

    <template #cell:action="{ row }">
      <UiBadge :variant="actionVariant(row.action)">{{ row.action }}</UiBadge>
    </template>

    <template #cell:module="{ row }">
      <div class="cell-strong">{{ row.module || '—' }}</div>
      <div class="cell-sub">{{ row.model_type || '' }}</div>
    </template>

    <template #cell:created_at="{ row }">
      <span class="cell-nowrap cell-sub">{{ row.created_at }}</span>
    </template>
  </UiDataTable>
</template>
