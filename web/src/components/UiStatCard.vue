<script setup>
import { computed } from 'vue'

import UiIcon from './UiIcon.vue'

const props = defineProps({
  label: { type: String, required: true },
  value: { type: [String, Number], default: '—' },
  sub: { type: String, default: '' },
  icon: { type: String, default: 'bx-grid-alt' },
  accent: { type: String, default: 'brand' },
  badge: { type: String, default: '' },
  sparkline: { type: String, default: 'M 5 18 Q 25 16, 50 13 T 95 4' },
  hint: { type: String, default: 'Bulan ini' },
})

const classes = computed(() => ['ui-stat-card', props.accent === 'brand' ? '' : `is-${props.accent}`])
</script>

<template>
  <article :class="classes">
    <span class="ui-stat-card__bar" aria-hidden="true" />
    <div class="ui-stat-card__top">
      <div>
        <p class="ui-stat-card__label">{{ label }}</p>
        <div class="ui-stat-card__value-row">
          <span class="ui-stat-card__value">{{ value }}</span>
          <span v-if="badge" class="ui-badge ui-badge-success is-plain">{{ badge }}</span>
        </div>
        <p class="ui-stat-card__sub">{{ sub }}</p>
      </div>
      <span class="ui-stat-card__icon">
        <UiIcon :name="icon" />
      </span>
    </div>
    <div class="ui-stat-card__foot">
      <svg class="ui-stat-card__spark" viewBox="0 0 100 24" aria-hidden="true">
        <path :d="sparkline" />
      </svg>
      <span class="ui-stat-card__hint">{{ hint }}</span>
    </div>
  </article>
</template>
