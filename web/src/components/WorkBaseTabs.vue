<script setup>
// Pita tab work base. Selalu tampil walau instalasi hanya punya satu work base
// (keputusan aplikasi lama): tab memberi konteks buku yang sedang dibaca dan
// hidup di URL sebagai ?tab=KODE.
import { computed, onMounted } from 'vue'

import { useWorkBaseStore } from '@/stores/workBase'

const workBase = useWorkBaseStore()

const tabs = computed(() =>
  workBase.activeItems.map((item) => ({
    key: item.code,
    label: `${item.code} · ${item.name}`,
    icon: 'bx-map-pin',
  })),
)

onMounted(() => {
  workBase.fetch().catch(() => [])
})
</script>

<template>
  <UiTabs :tabs="tabs" query="tab" variant="strip" aria-label="Pilih work base" />
</template>
