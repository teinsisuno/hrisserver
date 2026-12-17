<script setup>
defineProps({
  items: { type: Array, default: () => [] },
})
</script>

<template>
  <div v-if="!items.length" class="ui-empty" style="padding: 24px">
    <i class="bx bx-gift" style="font-size: 26px" aria-hidden="true" />
    <div class="ui-empty__title">Tidak ada ultah bulan ini.</div>
  </div>

  <div v-else class="side-list side-list__scroll">
    <div v-for="item in items" :key="item.id" class="side-list__item">
      <span class="side-list__avatar" style="color: var(--warning); background: var(--warning-soft)">
        <i class="bx bx-gift" aria-hidden="true" />
      </span>
      <div class="side-list__body">
        <div class="side-list__title">{{ item.name }}</div>
        <div class="side-list__meta">{{ item.department }}</div>
      </div>
      <UiBadge variant="warning">{{ item.dob }}</UiBadge>
    </div>
  </div>
</template>
