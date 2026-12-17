<script setup>
// Tabel matriks izin V/C/U/D per resource, dikelompokkan per modul.
// Komponen ini tidak menyimpan keadaan sendiri: perubahan dikirim ke induk
// lewat `toggle` supaya aturan V→C/U/D tetap di satu tempat.
import { computed } from 'vue'

const props = defineProps({
  groups: { type: Array, default: () => [] },
  matrix: { type: Object, default: () => ({}) },
  engines: { type: Array, default: () => [] },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['toggle'])

const BIT_KEYS = ['v', 'c', 'u', 'd']
const BIT_LABEL = { v: 'Lihat', c: 'Tambah', u: 'Ubah', d: 'Hapus' }

const visibleGroups = computed(() =>
  props.groups
    .filter((group) => props.engines.includes(group.engine))
    .map((group) => ({ ...group, granted: group.items.filter((item) => isGranted(item)).length })),
)

function bits(resource) {
  return props.matrix[resource] ?? { v: false, c: false, u: false, d: false }
}

function isGranted(item) {
  const value = bits(item.resource)
  if (item.mode === 'action') return Boolean(value[actionKey(item)])
  return BIT_KEYS.some((key) => value[key])
}

function actionKey(item) {
  return { view: 'v', create: 'c', update: 'u', delete: 'd' }[item.action_bit] ?? 'c'
}

function columnKey(item, bit) {
  return item.mode === 'action' ? actionKey(item) : bit
}

function checked(item, bit) {
  return Boolean(bits(item.resource)[columnKey(item, bit)])
}

function onToggle(item, bit, event) {
  if (props.disabled) return
  emit('toggle', {
    resource: item.resource,
    bit: columnKey(item, bit),
    checked: event.target.checked,
    mode: item.mode,
    actionBit: item.action_bit,
  })
}
</script>

<template>
  <div class="ui-table-wrap iam-matrix">
    <table class="ui-table">
      <thead>
        <tr>
          <th>Izin</th>
          <th v-for="bit in BIT_KEYS" :key="bit" class="is-center" style="width: 78px">
            {{ BIT_LABEL[bit] }}
          </th>
        </tr>
      </thead>
      <tbody>
        <template v-for="group in visibleGroups" :key="`${group.engine}-${group.name}`">
          <tr class="iam-matrix__group">
            <td :colspan="5">
              <span>{{ group.name }}</span>
              <span class="iam-matrix__count">{{ group.granted }}/{{ group.items.length }}</span>
            </td>
          </tr>
          <tr v-for="item in group.items" :key="item.resource">
            <td>
              <span class="iam-matrix__label">
                <span class="cell-strong">{{ item.label }}</span>
                <UiBadge v-if="item.mode === 'action'" variant="info" plain>Aksi</UiBadge>
              </span>
              <span class="cell-sub ui-mono">{{ item.resource }}</span>
            </td>
            <td v-for="bit in BIT_KEYS" :key="bit" class="is-center">
              <span v-if="item.mode === 'action' && columnKey(item, bit) !== bit" class="ui-text-xs">—</span>
              <input
                v-else
                type="checkbox"
                class="ui-checkbox"
                :checked="checked(item, bit)"
                :disabled="disabled"
                :aria-label="`${item.label} — ${BIT_LABEL[columnKey(item, bit)]}`"
                @change="onToggle(item, bit, $event)"
              />
            </td>
          </tr>
        </template>
      </tbody>
    </table>
  </div>
</template>
