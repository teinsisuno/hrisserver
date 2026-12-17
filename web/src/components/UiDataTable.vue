<script setup>
import { computed, ref, watch } from 'vue'

import UiEmptyState from './UiEmptyState.vue'
import UiPagination from './UiPagination.vue'

const props = defineProps({
  columns: { type: Array, required: true },
  rows: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  emptyText: { type: String, default: 'Belum ada data.' },
  emptyDescription: { type: String, default: '' },
  rowKey: { type: String, default: 'id' },
  dense: { type: Boolean, default: false },
  fixed: { type: Boolean, default: false },
  skeletonRows: { type: Number, default: 5 },
  // Pengurutan & paginasi.
  sortable: { type: Boolean, default: true },
  serverSort: { type: Boolean, default: false },
  sortKey: { type: String, default: '' },
  sortDirection: { type: String, default: 'asc' },
  paginated: { type: Boolean, default: true },
  page: { type: Number, default: 1 },
  perPage: { type: Number, default: 10 },
  total: { type: Number, default: null },
  perPageOptions: { type: Array, default: () => [10, 20, 50, 100] },
})

const emit = defineEmits(['row-click', 'sort', 'update:page', 'update:perPage'])

/* --------------------------------------------------------------- urutan -- */

const sortKeyState = ref(props.sortKey)
const sortDirectionState = ref(props.sortDirection === 'desc' ? 'desc' : 'asc')

watch(
  () => props.sortKey,
  (value) => { sortKeyState.value = value ?? '' },
)
watch(
  () => props.sortDirection,
  (value) => { sortDirectionState.value = value === 'desc' ? 'desc' : 'asc' },
)

function isSortable(column) {
  if (!props.sortable) return false
  if (column.sortable === false) return false
  if (column.key === 'actions' || !column.label) return false
  return true
}

function ariaSort(column) {
  if (!isSortable(column) || sortKeyState.value !== column.key) return undefined
  return sortDirectionState.value === 'desc' ? 'descending' : 'ascending'
}

function handleSort(column) {
  if (!isSortable(column)) return
  if (sortKeyState.value === column.key) {
    sortDirectionState.value = sortDirectionState.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKeyState.value = column.key
    sortDirectionState.value = 'asc'
  }
  emit('sort', { key: sortKeyState.value, direction: sortDirectionState.value })
}

function columnValue(row, column) {
  if (typeof column.sortValue === 'function') return column.sortValue(row)
  return row?.[column.key]
}

function compareValues(a, b) {
  if (typeof a === 'number' && typeof b === 'number') return a - b
  return String(a).localeCompare(String(b), 'id', { numeric: true, sensitivity: 'base' })
}

const sortedRows = computed(() => {
  if (props.serverSort || !sortKeyState.value) return props.rows
  const column = props.columns.find((item) => item.key === sortKeyState.value)
  if (!column) return props.rows
  const direction = sortDirectionState.value === 'desc' ? -1 : 1
  return [...props.rows].sort((left, right) => {
    const a = columnValue(left, column)
    const b = columnValue(right, column)
    const aEmpty = a === null || a === undefined || a === ''
    const bEmpty = b === null || b === undefined || b === ''
    if (aEmpty && bEmpty) return 0
    if (aEmpty) return 1
    if (bEmpty) return -1
    return compareValues(a, b) * direction
  })
})

/* ------------------------------------------------------------ paginasi -- */

const pageState = ref(props.page)
const perPageState = ref(props.perPage)

watch(() => props.page, (value) => { pageState.value = value })
watch(() => props.perPage, (value) => { perPageState.value = value })

const isServerPaged = computed(() => props.total !== null && props.total !== undefined)
const totalCount = computed(() => (isServerPaged.value ? props.total : sortedRows.value.length))
const lastPage = computed(() => Math.max(1, Math.ceil(totalCount.value / Math.max(1, perPageState.value))))
const safePage = computed(() => Math.min(Math.max(1, pageState.value), lastPage.value))

const visibleRows = computed(() => {
  if (!props.paginated) return sortedRows.value
  if (isServerPaged.value) return props.rows
  const start = (safePage.value - 1) * perPageState.value
  return sortedRows.value.slice(start, start + perPageState.value)
})

watch([totalCount, perPageState], () => {
  if (pageState.value > lastPage.value) {
    pageState.value = lastPage.value
    emit('update:page', lastPage.value)
  }
})

function changePage(page) {
  pageState.value = page
  emit('update:page', page)
}

function changePerPage(perPage) {
  perPageState.value = perPage
  emit('update:perPage', perPage)
  if (pageState.value !== 1) {
    pageState.value = 1
    emit('update:page', 1)
  }
}

const showPagination = computed(() => props.paginated && !props.loading && totalCount.value > 0)

/* ------------------------------------------------------------- tampilan -- */

const hasRows = computed(() => props.rows.length > 0)

function widthStyle(column) {
  if (!column.width) return null
  return { width: typeof column.width === 'number' ? `${column.width}px` : column.width }
}

function cellClass(column) {
  return [
    column.align === 'num' ? 'is-num' : '',
    column.align === 'center' ? 'is-center' : '',
    column.class || '',
  ]
}
</script>

<template>
  <div class="ui-datatable">
  <div class="ui-table-wrap">
    <table class="ui-table" :class="{ 'ui-table--fixed': fixed, 'is-dense': dense }">
      <thead>
        <tr>
          <th
            v-for="column in columns"
            :key="column.key"
            :style="widthStyle(column)"
            :class="[cellClass(column), isSortable(column) ? 'is-sortable' : '']"
            :aria-sort="ariaSort(column)"
            @click="handleSort(column)"
          >
            <span v-if="isSortable(column)" class="ui-sort">
              {{ column.label }}
              <i class="bx bx-sort" aria-hidden="true" />
            </span>
            <template v-else>{{ column.label }}</template>
          </th>
        </tr>
      </thead>

      <tbody v-if="loading">
        <tr v-for="n in skeletonRows" :key="`skeleton-${n}`">
          <td v-for="column in columns" :key="column.key">
            <span class="ui-skeleton" style="width: 70%" />
          </td>
        </tr>
      </tbody>

      <tbody v-else-if="!hasRows">
        <tr>
          <td :colspan="columns.length">
            <UiEmptyState :title="emptyText" :description="emptyDescription" />
          </td>
        </tr>
      </tbody>

      <tbody v-else>
        <tr
          v-for="(row, index) in visibleRows"
          :key="row[rowKey] ?? index"
          @click="$emit('row-click', row)"
        >
          <td v-for="column in columns" :key="column.key" :class="cellClass(column)">
            <slot :name="`cell:${column.key}`" :row="row" :value="row[column.key]" :index="index">
              {{ row[column.key] ?? '—' }}
            </slot>
          </td>
        </tr>
      </tbody>
    </table>
  </div>

  <UiPagination
    v-if="showPagination"
    :page="safePage"
    :last-page="lastPage"
    :total="totalCount"
    :per-page="perPageState"
    :per-page-options="perPageOptions"
    @update:page="changePage"
    @update:perPage="changePerPage"
  />
  </div>
</template>
