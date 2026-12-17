<script setup>
import { computed } from 'vue'

const props = defineProps({
  page: { type: Number, default: 1 },
  lastPage: { type: Number, default: 1 },
  total: { type: Number, default: 0 },
  perPage: { type: Number, default: 20 },
  perPageOptions: { type: Array, default: () => [10, 20, 50, 100] },
  showPerPage: { type: Boolean, default: true },
})

const emit = defineEmits(['update:page', 'update:perPage'])

const from = computed(() => (props.total === 0 ? 0 : (props.page - 1) * props.perPage + 1))
const to = computed(() => Math.min(props.page * props.perPage, props.total))

const perPageChoices = computed(() => {
  const list = [...props.perPageOptions]
  if (!list.includes(props.perPage)) list.push(props.perPage)
  return [...new Set(list)].sort((a, b) => a - b)
})

const pages = computed(() => {
  const last = Math.max(1, props.lastPage)
  const current = Math.min(Math.max(1, props.page), last)
  const set = new Set([1, last, current - 1, current, current + 1])
  return [...set].filter((page) => page >= 1 && page <= last).sort((a, b) => a - b)
})

function go(page) {
  if (page < 1 || page > props.lastPage || page === props.page) return
  emit('update:page', page)
}

function changePerPage(event) {
  const value = Number(event.target.value)
  if (!value || value === props.perPage) return
  emit('update:perPage', value)
  if (props.page !== 1) emit('update:page', 1)
}
</script>

<template>
  <div class="ui-pagination">
    <label v-if="showPerPage" class="ui-pagination__per">
      <span>Tampilkan</span>
      <select
        class="ui-control ui-control-sm ui-select ui-pagination__select"
        :value="perPage"
        aria-label="Baris per halaman"
        @change="changePerPage"
      >
        <option v-for="choice in perPageChoices" :key="choice" :value="choice">{{ choice }}</option>
      </select>
      <span>baris</span>
    </label>
    <span>Menampilkan {{ from }}–{{ to }} dari {{ total }}</span>
    <span class="ui-pagination__spacer" />
    <div class="ui-pagination__pages">
      <button class="ui-page-btn" type="button" :disabled="page <= 1" aria-label="Halaman sebelumnya" @click="go(page - 1)">
        <UiIcon name="bx-chevron-left" />
      </button>
      <template v-for="(item, index) in pages" :key="`${item}-${index}`">
        <span v-if="index > 0 && item - pages[index - 1] > 1" class="ui-hint">…</span>
        <button
          class="ui-page-btn"
          type="button"
          :aria-current="item === page ? 'page' : undefined"
          :disabled="item === page"
          @click="go(item)"
        >
          {{ item }}
        </button>
      </template>
      <button class="ui-page-btn" type="button" :disabled="page >= lastPage" aria-label="Halaman berikutnya" @click="go(page + 1)">
        <UiIcon name="bx-chevron-right" />
      </button>
    </div>
  </div>
</template>
