<script setup>
import { computed, onMounted, ref } from 'vue'

import { api } from '@/lib/api'
import { formatDateLong, formatRupiahShort, greeting } from '@/lib/format'
import { useAuthStore } from '@/stores/auth'
import AuditLogPanel from './components/AuditLogPanel.vue'
import BirthdayPanel from './components/BirthdayPanel.vue'
import ContractsPanel from './components/ContractsPanel.vue'
import PayrollBarChart from './components/PayrollBarChart.vue'

const auth = useAuthStore()

const loading = ref(true)
const error = ref('')
const data = ref(null)

const stats = computed(() => data.value?.stats ?? {})
const chart = computed(() => data.value?.payroll_chart ?? [])
const contracts = computed(() => data.value?.contracts_expiring ?? [])
const auditLogs = computed(() => data.value?.recent_audit_logs ?? [])
const birthdays = computed(() => data.value?.birthdays ?? [])

const firstName = computed(
  () => (auth.user?.name ?? '').trim().split(/\s+/)[0] || 'Admin',
)
const subtitle = computed(
  () => `${formatDateLong(new Date())} · KPI & aktivitas HRIS hari ini`,
)

const cards = computed(() => [
  {
    label: 'Total Karyawan',
    value: stats.value.total_karyawan ?? '—',
    sub: 'Karyawan aktif',
    icon: 'bx-group',
    accent: 'brand',
    badge: 'Aktif',
    sparkline: 'M 5 18 Q 25 16, 50 13 T 95 4',
  },
  {
    label: 'Cuti Periode Ini',
    value: stats.value.cuti_periode_ini ?? '—',
    sub: 'CT bulan ini',
    icon: 'bx-calendar-x',
    accent: 'success',
    sparkline: 'M 5 14 L 22 18 L 42 8 L 62 16 L 82 6 L 95 9',
  },
  {
    label: 'Izin Periode Ini',
    value: stats.value.izin_periode_ini ?? '—',
    sub: 'ITM bulan ini',
    icon: 'bx-time-five',
    accent: 'warning',
    sparkline: 'M 5 18 L 20 16 L 38 9 L 58 18 L 78 14 L 95 12',
  },
  {
    label: 'Total Payroll',
    value: formatRupiahShort(stats.value.total_payroll ?? 0),
    sub:
      stats.value.total_payroll_mode === 'on_the_fly'
        ? 'Estimasi bulan berjalan'
        : 'Realisasi bulan ini',
    icon: 'bx-money',
    accent: 'info',
    badge: 'Aktif',
    sparkline: 'M 5 18 Q 30 16, 55 10 T 95 3',
  },
])

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api.get('/core/dashboard')
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat dashboard.'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <UiPageHeader :title="`${greeting()}, ${firstName}`" :subtitle="subtitle">
      <template #badge>
        <span class="dash-live"><span class="dash-live__dot" />Live</span>
      </template>
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loading" @click="load">
          <UiIcon name="bx-refresh" />
          <span>Refresh</span>
        </UiButton>
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat dashboard">
      <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="load">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <div class="dash-kpi">
      <UiStatCard
        v-for="card in cards"
        :key="card.label"
        :label="card.label"
        :value="card.value"
        :sub="card.sub"
        :icon="card.icon"
        :accent="card.accent"
        :badge="card.badge || ''"
        :sparkline="card.sparkline"
      />
    </div>

    <div class="dash-grid">
      <UiCard
        class="dash-col-2"
        title="Progress Gaji Bulanan"
        description="6 periode terakhir · pay_records"
      >
        <div v-if="loading" class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 70%" />
          <span class="ui-skeleton" style="width: 50%" />
        </div>
        <PayrollBarChart v-else :items="chart" />
      </UiCard>

      <UiCard class="dash-col-1 dash-list-card" title="Kontrak Berakhir">
        <div v-if="loading" class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 80%" />
          <span class="ui-skeleton" style="width: 55%" />
        </div>
        <ContractsPanel v-else :items="contracts" />
      </UiCard>
    </div>

    <div class="dash-grid">
      <UiCard class="dash-col-2 dash-table-card" title="Aktivitas Terbaru" flush>
        <div v-if="loading" class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 85%" />
          <span class="ui-skeleton" style="width: 60%" />
        </div>
        <AuditLogPanel v-else :items="auditLogs" />
      </UiCard>

      <UiCard class="dash-col-1 dash-list-card" title="Ulang Tahun Bulan Ini">
        <div v-if="loading" class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 75%" />
          <span class="ui-skeleton" style="width: 50%" />
        </div>
        <BirthdayPanel v-else :items="birthdays" />
      </UiCard>
    </div>
  </div>
</template>
