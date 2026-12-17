<script setup>
import { computed, onMounted, reactive, ref } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import CalendarFormModal from './components/CalendarFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const calendars = ref([])
const loading = ref(true)
const error = ref('')
const filters = reactive({ search: '', year: '' })

const form = reactive({ open: false, item: null, saving: false, errors: {} })
const confirm = reactive({ open: false, row: null, saving: false })

const availableYears = computed(() => {
  const years = new Set(calendars.value.map((row) => Number(row.year)))
  return [...years].filter(Boolean).sort((a, b) => b - a)
})

const filteredCalendars = computed(() => {
  const search = filters.search.trim().toLowerCase()
  return calendars.value.filter((row) => {
    if (filters.year && Number(row.year) !== Number(filters.year)) return false
    if (!search) return true
    return row.name.toLowerCase().includes(search) || row.code.toLowerCase().includes(search)
  })
})

const dayNames = { 1: 'Senin', 2: 'Selasa', 3: 'Rabu', 4: 'Kamis', 5: 'Jumat', 6: 'Sabtu', 7: 'Minggu' }

function dayPatternLabel(row) {
  const off = Array.isArray(row.weekend_days) ? row.weekend_days : []
  const half = Array.isArray(row.half_day_days) ? row.half_day_days : []
  const parts = []
  if (off.length) parts.push(`Libur: ${off.map((day) => dayNames[day] || day).join(', ')}`)
  if (half.length) parts.push(`Setengah hari: ${half.map((day) => dayNames[day] || day).join(', ')}`)
  return parts.length ? parts.join(' · ') : 'Semua hari kerja'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await api.page('/core/schedule/calendars?per_page=100')
    calendars.value = result.data ?? []
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat kalender.'
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.item = null
  form.errors = {}
  form.open = true
}

function openEdit(row) {
  form.item = row
  form.errors = {}
  form.open = true
}

async function save(payload) {
  form.saving = true
  form.errors = {}
  try {
    if (form.item) {
      await api.put(`/core/schedule/calendars/${form.item.id}`, payload)
      toast.success('Kalender berhasil diperbarui.')
    } else {
      await api.post('/core/schedule/calendars', payload)
      toast.success('Kalender berhasil ditambahkan.')
    }
    form.open = false
    await load()
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan kalender.')
  } finally {
    form.saving = false
  }
}

function askDelete(row) {
  confirm.row = row
  confirm.open = true
}

async function doDelete() {
  if (!confirm.row) return
  confirm.saving = true
  try {
    await api.delete(`/core/schedule/calendars/${confirm.row.id}`)
    toast.success('Kalender berhasil dihapus.')
    confirm.open = false
    await load()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus kalender.')
  } finally {
    confirm.saving = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Kalender Kerja" subtitle="Kelola kalender kerja dan hari libur perusahaan.">
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loading" @click="load">
          <UiIcon name="bx-refresh" />
          <span>Muat ulang</span>
        </UiButton>
        <UiActionButton
          v-if="canCreate('schedule.calendar')"
          resource="schedule.calendar"
          action="create"
          icon="bx-plus"
          label="Tambah Kalender"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat kalender">
      <div class="dom-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="load">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <div class="dm-filter-panel">
      <input
        v-model="filters.search"
        class="ui-control"
        type="search"
        placeholder="Cari kalender..."
        aria-label="Cari kalender"
      />
      <select v-model="filters.year" class="ui-control ui-select dm-year-filter" aria-label="Filter tahun">
        <option value="">Semua Tahun</option>
        <option v-for="year in availableYears" :key="year" :value="year">{{ year }}</option>
      </select>
    </div>

    <div v-if="loading" class="dm-calendar-grid">
      <div v-for="n in 3" :key="n" class="dm-calendar-card dm-calendar-card--skeleton">
        <span class="ui-skeleton" style="width: 55%; height: 18px" />
        <span class="ui-skeleton" style="width: 30%; height: 14px; margin-top: 10px" />
      </div>
    </div>

    <div v-else-if="filteredCalendars.length" class="dm-calendar-grid">
      <article v-for="row in filteredCalendars" :key="row.id" class="dm-calendar-card">
        <div class="dm-calendar-card__actions">
          <UiActionButton
            v-if="canUpdate('schedule.calendar')"
            resource="schedule.calendar"
            action="update"
            icon="bx-pencil"
            icon-only
            size="sm"
            variant="ghost"
            title="Edit kalender"
            @click="openEdit(row)"
          />
          <UiActionButton
            v-if="canDelete('schedule.calendar')"
            resource="schedule.calendar"
            action="delete"
            icon="bx-trash"
            icon-only
            size="sm"
            variant="ghost"
            title="Hapus kalender"
            @click="askDelete(row)"
          />
        </div>

        <div>
          <h3 class="dm-calendar-card__title">{{ row.name }}</h3>
          <span class="dm-calendar-card__year">Tahun {{ row.year }}</span>
          <UiBadge v-if="row.is_default" variant="primary" class="dom-badge-inline">Utama</UiBadge>

          <div class="dm-calendar-card__meta">
            <span><UiIcon name="bx-buildings" /> Semua Cabang</span>
            <span><UiIcon name="bx-calendar" /> {{ dayPatternLabel(row) }}</span>
            <span><UiIcon name="bx-gift" /> {{ row.holiday_count }} Hari Libur Terdaftar</span>
          </div>
        </div>

        <div class="dm-calendar-card__foot">
          <RouterLink
            :to="{ name: 'core.schedule.kalender.detail', params: { id: row.id } }"
            class="dm-calendar-card__link"
          >
            Lihat Detail <UiIcon name="bx-right-arrow-alt" />
          </RouterLink>
          <UiStatusBadge :active="row.is_active" />
        </div>
      </article>
    </div>

    <UiEmptyState
      v-else
      icon="bx-calendar"
      title="Belum ada kalender yang sesuai filter"
      description="Tambah kalender baru atau ubah filter pencarian."
    />

    <CalendarFormModal
      :open="form.open"
      :item="form.item"
      :calendars="calendars"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus Kalender"
      :message="confirm.row ? `Apakah Anda yakin ingin menghapus kalender '${confirm.row.name}'? Hari libur di dalamnya (${confirm.row.holiday_count}) harus dihapus terlebih dahulu.` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>
