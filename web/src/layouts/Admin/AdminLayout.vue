<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import { useEngineStore } from '@/stores/engine'
import AdminSidebar from './Sidebar.vue'
import AdminTopbar from './Topbar.vue'
import AdminFooter from './Footer.vue'

const engine = useEngineStore()
const route = useRoute()
const title = computed(() => route.meta?.title ?? '')
</script>

<template>
  <div class="ui-shell" :class="{ 'is-collapsed': engine.sidebarCollapsed }">
    <AdminSidebar />
    <div class="ui-shell__main">
      <AdminTopbar :title="title" />
      <main class="ui-main">
        <router-view />
      </main>
      <AdminFooter />
    </div>
  </div>
</template>
