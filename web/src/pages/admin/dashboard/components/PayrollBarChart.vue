<script setup>
// Grafik batang payroll 6 periode terakhir (kotor & bersih).
// Warna sengaja disamakan dengan aplikasi lama agar tampilan tidak bergeser.
import { computed } from 'vue'

import { formatRupiahShort } from '@/lib/format'

const props = defineProps({
  items: { type: Array, default: () => [] },
})

const max = computed(() => {
  let highest = 0
  for (const item of props.items) {
    highest = Math.max(highest, Number(item.total_kotor) || 0, Number(item.total_bersih) || 0)
  }
  return highest || 1
})

const totalKotor = computed(() =>
  props.items.reduce((sum, item) => sum + (Number(item.total_kotor) || 0), 0),
)
const totalRows = computed(() =>
  props.items.reduce((sum, item) => sum + (Number(item.count) || 0), 0),
)

function barStyle(value) {
  const amount = Number(value) || 0
  if (amount <= 0) return { height: '6px' }
  return { height: `${Math.max(4, Math.round((amount / max.value) * 100))}%` }
}
</script>

<template>
  <div v-if="!items.length" class="ui-empty" style="padding: 24px">
    <i class="bx bx-bar-chart-alt-2" style="font-size: 26px" aria-hidden="true" />
    <div class="ui-empty__title">Belum ada data payroll.</div>
  </div>

  <div v-else class="pay-chart">
    <div class="pay-chart__legend">
      <span><span class="pay-chart__dot is-kotor" /> Kotor</span>
      <span><span class="pay-chart__dot is-bersih" /> Bersih</span>
      <span class="ui-stat-card__hint" style="margin-left: auto">
        max {{ formatRupiahShort(max) }}
      </span>
    </div>

    <div class="pay-chart__area">
      <div v-for="item in items" :key="item.period_id" class="pay-chart__col">
        <div class="pay-chart__bars">
          <div class="pay-chart__tip">
            <div class="pay-chart__tip-kotor">Kotor {{ formatRupiahShort(item.total_kotor) }}</div>
            <div class="pay-chart__tip-bersih">Bersih {{ formatRupiahShort(item.total_bersih) }}</div>
          </div>
          <div
            class="pay-chart__bar"
            :class="{ 'is-empty': !item.total_kotor }"
            :style="barStyle(item.total_kotor)"
          />
          <div
            class="pay-chart__bar is-bersih"
            :class="{ 'is-empty': !item.total_bersih }"
            :style="barStyle(item.total_bersih)"
          />
        </div>
        <div class="pay-chart__label">{{ item.label }}</div>
        <div class="pay-chart__count">{{ item.count > 0 ? `${item.count} org` : '—' }}</div>
      </div>
    </div>

    <div class="pay-chart__foot">
      <span>
        Total {{ items.length }} periode <b>{{ formatRupiahShort(totalKotor) }}</b>
        · {{ totalRows }} data
      </span>
    </div>
  </div>
</template>
