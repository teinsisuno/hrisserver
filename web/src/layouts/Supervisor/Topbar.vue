<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import EngineToggle from '@/components/EngineToggle.vue'
import UiAvatar from '@/components/UiAvatar.vue'
import UiIcon from '@/components/UiIcon.vue'
import { useTheme } from '@/lib/theme'
import { useAuthStore } from '@/stores/auth'
import { useEngineStore } from '@/stores/engine'

defineProps({
  title: { type: String, default: '' },
})

const auth = useAuthStore()
const engine = useEngineStore()
const router = useRouter()
const { isDark, toggle } = useTheme()

const menuOpen = ref(false)
const userRoot = ref(null)

function onDocumentClick(event) {
  if (userRoot.value && !userRoot.value.contains(event.target)) {
    menuOpen.value = false
  }
}

onMounted(() => document.addEventListener('click', onDocumentClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocumentClick))

async function signOut() {
  await auth.logout()
  router.push('/login')
}
</script>

<template>
  <header class="ui-topbar is-audit">
    <button
      type="button"
      class="ui-btn ui-btn-ghost ui-btn-icon"
      :title="engine.sidebarCollapsed ? 'Buka sidebar' : 'Ciutkan sidebar'"
      @click="engine.toggleSidebar()"
    >
      <UiIcon name="bx-menu" />
    </button>

    <span class="ui-topbar__title topbar-title">
      <span class="ui-badge ui-badge-info is-plain">AUDIT</span>
      {{ title }}
    </span>
    <span class="ui-topbar__spacer" />

    <EngineToggle />

    <button
      type="button"
      class="ui-topbar__icon"
      :title="isDark ? 'Mode terang' : 'Mode gelap'"
      @click="toggle()"
    >
      <UiIcon :name="isDark ? 'bx-sun' : 'bx-moon'" />
    </button>

    <div ref="userRoot" class="topbar-user">
      <button
        type="button"
        class="ui-topbar__user"
        :aria-expanded="menuOpen"
        @click.stop="menuOpen = !menuOpen"
      >
        <UiAvatar :name="auth.user?.name || ''" />
        <span class="ui-topbar__user-meta">
          <span class="ui-topbar__user-name">{{ auth.user?.name }}</span>
          <span class="ui-topbar__user-role">{{ auth.roleLabel }}</span>
        </span>
        <UiIcon name="bx-chevron-down" size="14" />
      </button>

      <div v-if="menuOpen" class="topbar-user__menu">
        <div class="topbar-user__identity">
          <div class="topbar-user__name">{{ auth.user?.name }}</div>
          <div class="topbar-user__role">{{ auth.user?.email }}</div>
        </div>
        <button type="button" class="topbar-user__item is-danger" @click="signOut">
          <UiIcon name="bx-log-out" />
          Keluar
        </button>
      </div>
    </div>
  </header>
</template>
