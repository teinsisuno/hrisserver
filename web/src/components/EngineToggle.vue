<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import UiIcon from './UiIcon.vue'
import UiTooltip from './UiTooltip.vue'
import { useAuthStore } from '@/stores/auth'
import { useEngineStore } from '@/stores/engine'

const auth = useAuthStore()
const engine = useEngineStore()
const router = useRouter()

const canSwitch = computed(
  () =>
    auth.engineAccess.includes('core') &&
    auth.engineAccess.includes('supervisor') &&
    auth.can('engine.switch', 'view', 'core'),
)

function go(target) {
  if (target === engine.active) return
  router.push(target === 'supervisor' ? '/supervisor/dashboard' : '/admin/dashboard')
}
</script>

<template>
  <UiTooltip v-if="canSwitch" content="Pindah ruang kerja">
    <div class="engine-toggle" role="tablist" aria-label="Ruang kerja">
      <button
        type="button"
        role="tab"
        class="engine-toggle__item"
        :class="{ 'is-active': engine.active === 'core' }"
        :aria-selected="engine.active === 'core'"
        @click="go('core')"
      >
        <UiIcon name="bx-grid-alt" />
        Core
      </button>
      <button
        type="button"
        role="tab"
        class="engine-toggle__item is-audit"
        :class="{ 'is-active': engine.active === 'supervisor' }"
        :aria-selected="engine.active === 'supervisor'"
        @click="go('supervisor')"
      >
        <UiIcon name="bx-shield-quarter" />
        Supervisor
      </button>
    </div>
  </UiTooltip>
</template>
