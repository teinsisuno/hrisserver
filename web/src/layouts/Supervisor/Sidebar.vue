<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import UiIcon from '@/components/UiIcon.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()

const items = computed(() =>
  [
    {
      title: 'Dashboard',
      icon: 'bx-shield-quarter',
      to: '/supervisor/dashboard',
      resource: 'sup.dashboard',
    },
  ].filter((item) => !item.resource || auth.can(item.resource, 'view', 'supervisor')),
)

function isActive(to) {
  return route.path === to || route.path.startsWith(`${to}/`)
}
</script>

<template>
  <aside class="ui-shell__side">
    <div class="ui-shell__brand">
      <span class="ui-shell__brand-mark">A</span>
      <span class="ui-shell__brand-name">HRIS · Audit</span>
    </div>
    <nav class="ui-nav">
      <div class="ui-nav__group">
        <div class="ui-nav__label">Audit</div>
        <router-link
          v-for="item in items"
          :key="item.to"
          class="ui-nav__item"
          :class="{ 'is-active': isActive(item.to) }"
          :to="item.to"
        >
          <UiIcon :name="item.icon" />
          <span class="ui-nav__item-text">{{ item.title }}</span>
        </router-link>
      </div>
    </nav>
  </aside>
</template>
