<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import { useEngineStore } from '@/stores/engine'
import SupervisorSidebar from './Sidebar.vue'
import SupervisorTopbar from './Topbar.vue'
import SupervisorFooter from './Footer.vue'

const engine = useEngineStore()
const route = useRoute()
const title = computed(() => route.meta?.title ?? '')
</script>

<template>
  <div class="ui-shell" :class="{ 'is-collapsed': engine.sidebarCollapsed }">
    <SupervisorSidebar />
    <div class="ui-shell__main">
      <SupervisorTopbar :title="title" />
      <main class="ui-main">
        <router-view />
      </main>
      <SupervisorFooter />
    </div>
  </div>
</template>
