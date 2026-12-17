<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { ApiError } from '@/lib/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const email = ref('')
const password = ref('')
const showPassword = ref(false)
const submitting = ref(false)
const error = ref('')

const notice = computed(() =>
  route.query.expired === '1' ? 'Sesi Anda berakhir. Silakan masuk kembali.' : '',
)

async function submit() {
  error.value = ''

  if (!email.value.trim() || !password.value) {
    error.value = 'Email dan kata sandi wajib diisi.'
    return
  }

  submitting.value = true
  try {
    await auth.login(email.value.trim(), password.value)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : auth.homePath
    await router.replace(redirect)
  } catch (cause) {
    error.value =
      cause instanceof ApiError ? cause.message : 'Tidak dapat masuk. Coba lagi.'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="auth">
    <section class="auth__art" aria-hidden="true">
      <div>
        <div class="auth__brand">
          <span class="auth__brand-mark">H</span>
          HRIS
        </div>
        <h2 class="auth__headline">Kelola SDM tanpa berpindah-pindah halaman.</h2>
        <p class="auth__lead">
          Data karyawan, jadwal, kehadiran, dan payroll dalam satu alur kerja —
          dengan ruang audit terpisah untuk pemeriksa eksternal.
        </p>
      </div>
      <div class="auth__points">
        <span><i class="bx bx-check-circle" aria-hidden="true" /> Hak akses per peran</span>
        <span><i class="bx bx-check-circle" aria-hidden="true" /> Riwayat perubahan terlacak</span>
        <span><i class="bx bx-check-circle" aria-hidden="true" /> Dua ruang kerja: core &amp; supervisor</span>
      </div>
    </section>

    <section class="auth__form">
      <form class="auth__card" @submit.prevent="submit">
        <div>
          <h1 class="auth__title">Masuk ke akun Anda</h1>
          <p class="auth__sub">Gunakan email kantor yang terdaftar.</p>
        </div>

        <UiAlert v-if="notice" variant="info" :title="notice" />
        <UiAlert v-if="error" variant="danger" :title="error" />

        <div class="ui-field">
          <label class="ui-label ui-label-required" for="login-email">Email</label>
          <div class="ui-control-wrap">
            <i class="bx bx-envelope ui-control-icon" aria-hidden="true" />
            <input
              id="login-email"
              v-model="email"
              class="ui-control has-icon"
              type="email"
              autocomplete="username"
              placeholder="nama@perusahaan.com"
              :disabled="submitting"
            />
          </div>
        </div>

        <div class="ui-field">
          <label class="ui-label ui-label-required" for="login-password">Kata sandi</label>
          <div class="ui-control-wrap">
            <i class="bx bx-lock-alt ui-control-icon" aria-hidden="true" />
            <input
              id="login-password"
              v-model="password"
              class="ui-control has-icon has-action"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              placeholder="••••••••"
              :disabled="submitting"
            />
            <button
              type="button"
              class="ui-control-action"
              :title="showPassword ? 'Sembunyikan' : 'Tampilkan'"
              @click="showPassword = !showPassword"
            >
              <i class="bx" :class="showPassword ? 'bx-hide' : 'bx-show'" aria-hidden="true" />
            </button>
          </div>
        </div>

        <UiButton type="submit" size="lg" block :loading="submitting">Masuk</UiButton>

        <p class="auth__foot">Butuh bantuan? Hubungi admin HR.</p>
      </form>
    </section>
  </div>
</template>
