<script setup>
// Satu simpul menu sidebar. Mendukung kedalaman berapa pun: item dengan
// `children` menjadi induk yang bisa dibuka/tutup, item dengan `to` menjadi
// tautan. Status buka disimpan induk (Sidebar) agar bisa dipersist.
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import UiIcon from '@/components/UiIcon.vue'

const props = defineProps({
  item: { type: Object, required: true },
  depth: { type: Number, default: 0 },
  openKeys: { type: Array, default: () => [] },
})

const emit = defineEmits(['toggle'])
const route = useRoute()

const hasChildren = computed(() => Boolean(props.item.children?.length))
const open = computed(() => props.openKeys.includes(props.item.key))

function isPathActive(to) {
  return Boolean(to) && (route.path === to || route.path.startsWith(`${to}/`))
}

function containsActive(item) {
  if (item.to) return isPathActive(item.to)
  return (item.children ?? []).some(containsActive)
}

const branchActive = computed(() => (props.item.children ?? []).some(containsActive))
</script>

<template>
  <div class="ui-nav__node" :class="{ 'is-nested': depth > 0 }">
    <template v-if="hasChildren">
      <button
        type="button"
        class="ui-nav__item ui-nav__item--parent"
        :class="{ 'is-parent-active': branchActive }"
        :aria-expanded="open ? 'true' : 'false'"
        :title="item.title"
        @click="emit('toggle', item.key)"
      >
        <UiIcon :name="item.icon" />
        <span class="ui-nav__item-text">{{ item.title }}</span>
        <UiIcon class="ui-nav__chevron" name="bx-chevron-down" />
      </button>

      <div v-show="open" class="ui-nav__children" role="group">
        <SidebarItem
          v-for="child in item.children"
          :key="child.to || child.key"
          :item="child"
          :depth="depth + 1"
          :open-keys="openKeys"
          @toggle="emit('toggle', $event)"
        />
      </div>
    </template>

    <router-link
      v-else
      class="ui-nav__item"
      :class="{ 'is-active': isPathActive(item.to) }"
      :to="item.to"
      :title="item.title"
    >
      <UiIcon :name="item.icon" />
      <span class="ui-nav__item-text">{{ item.title }}</span>
    </router-link>
  </div>
</template>
