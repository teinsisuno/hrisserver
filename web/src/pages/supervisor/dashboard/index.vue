<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

const hasCore = computed(() => auth.engineAccess.includes('core'))
</script>

<template>
  <div class="ui-page">
    <UiPageHeader
      title="Dashboard Audit"
      subtitle="Ruang kerja supervisor untuk pemeriksa eksternal."
    />

    <UiCard>
      <div class="ui-empty" style="padding: 48px 16px">
        <i class="bx bx-shield-quarter" style="font-size: 34px" aria-hidden="true" />
        <div class="ui-empty__title">Modul audit dibangun pada fase F5</div>
        <p class="ui-empty__desc" style="max-width: 520px">
          Engine supervisor sudah aktif: hak aksesnya terpisah, datanya akan disimpan di
          tabel <code>sup_*</code>, dan perhitungannya berdiri sendiri. Modul dataset,
          rekonsiliasi, dan laporan menyusul pada fase tersebut.
        </p>
        <UiButton v-if="hasCore" variant="secondary" @click="router.push('/admin/dashboard')">
          <UiIcon name="bx-arrow-back" />
          Kembali ke Core
        </UiButton>
      </div>
    </UiCard>
  </div>
</template>
