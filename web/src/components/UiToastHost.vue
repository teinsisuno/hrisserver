<script setup>
import { toasts, dismiss } from '@/lib/toast'
</script>

<template>
  <div class="ui-toast-stack" role="status" aria-live="polite">
    <div v-for="item in toasts" :key="item.id" class="ui-toast" :class="`is-${item.type}`">
      <i
        class="bx"
        :class="
          item.type === 'success'
            ? 'bx-check-circle'
            : item.type === 'danger'
              ? 'bx-error-circle'
              : 'bx-info-circle'
        "
        aria-hidden="true"
      />
      <span>{{ item.message }}</span>
      <button type="button" class="ui-row-action" aria-label="Tutup" @click="dismiss(item.id)">
        <i class="bx bx-x" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
