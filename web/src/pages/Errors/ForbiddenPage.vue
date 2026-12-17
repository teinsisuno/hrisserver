<script setup>
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

function goHome() {
  router.replace(auth.homePath)
}
</script>

<template>
  <div class="ui-page" style="padding: 48px 0">
    <div class="ui-card">
      <div class="ui-empty">
        <i class="bx bx-lock-alt" style="font-size: 34px" aria-hidden="true" />
        <div class="ui-empty__title">Akses ditolak</div>
        <p class="ui-empty__desc">
          Anda tidak memiliki izin untuk membuka halaman ini. Hubungi administrator
          bila akses memang diperlukan.
        </p>
        <UiButton variant="secondary" @click="goHome">
          <UiIcon name="bx-arrow-back" />
          Kembali
        </UiButton>
      </div>
    </div>
  </div>
</template>
