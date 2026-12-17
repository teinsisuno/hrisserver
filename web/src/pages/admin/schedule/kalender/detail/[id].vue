<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import HolidayFormModal from '../components/HolidayFormModal.vue'

const route = useRoute()
const router = useRouter()
const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const calendar = ref(null)
const holidays = ref([])
const loading = ref(true)
const error = ref('')
const currentMonth = ref(new Date().getMonth() + 1)
const holidayLoading = ref(false)

const form = reactive({ open: false, item: null, saving: false, errors: {} })
const confirm = reactive({ open: false, row: null, saving: false })

const monthNames = [
  'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
  'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
]
const weekdayLabels = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min']
const typeLabels = { nasional: 'Nasional', cuti_bersama: 'Cuti Bersama', perusahaan: 'Perusahaan', lainnya: 'Lainnya' }

const calendarID = computed(() => Number(route.params.id))

const monthLabel = computed(() => `${monthNames[currentMonth.value - 1]} ${calendar.value?.year ?? ''}`)

const daysInMonth = computed(() => {
  if (!calendar.value) return 0
  return new Date(calendar.value.year, currentMonth.value, 0).getDate()
})

const firstDayOffset = computed(() => {
  if (!calendar.value) return 0
  const dow = new Date(calendar.value.year, currentMonth.value - 1, 1).getDay()
  return dow === 0 ? 6 : dow - 1
})

const weekendDays = computed(() => new Set(calendar.value?.weekend_days ?? [7]))
const halfDayDays = computed(() => new Set(calendar.value?.half_day_days ?? []))

const holidayMap = computed(() => {
  const map = new Map()
  holidays.value.forEach((row) => map.set(String(row.date).substring(0, 10), row))
  return map
})

const sortedHolidays = computed(() =>
  [...holidays.value].sort((a, b) => String(a.date).localeCompare(String(b.date))),
)

function pad(value) {
  return String(value).padStart(2, '0')
}

function dateForDay(day) {
  return `${calendar.value.year}-${pad(currentMonth.value)}-${pad(day)}`
}

function isoWeekday(day) {
  const dow = new Date(calendar.value.year, currentMonth.value - 1, day).getDay()
  return dow === 0 ? 7 : dow
}

function isWeekendDay(day) {
  return weekendDays.value.has(isoWeekday(day))
}

function isHalfDay(day) {
  return halfDayDays.value.has(isoWeekday(day))
}

function holidayForDay(day) {
  return holidayMap.value.get(dateForDay(day)) || null
}

function dayClasses(day) {
  const holiday = holidayForDay(day)
  return {
    'is-weekend': !holiday && isWeekendDay(day),
    'is-half-day': !holiday && !isWeekendDay(day) && isHalfDay(day),
    'is-holiday': Boolean(holiday),
    'is-holiday-nasional': holiday?.type === 'nasional',
    'is-holiday-cuti': holiday?.type === 'cuti_bersama',
    'is-holiday-perusahaan': holiday?.type === 'perusahaan',
    'is-holiday-lainnya': holiday?.type === 'lainnya',
  }
}

function formatLong(value) {
  if (!value) return '—'
  const date = new Date(`${String(value).substring(0, 10)}T00:00:00`)
  if (Number.isNaN(date.getTime())) return String(value)
  return date.toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })
}

async function loadCalendar() {
  try {
    calendar.value = await api.get(`/core/schedule/calendars/${calendarID.value}`)
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat kalender.'
  }
}

async function loadHolidays() {
  if (!calendarID.value) return
  holidayLoading.value = true
  try {
    holidays.value = (await api.get(`/core/schedule/calendars/${calendarID.value}/holidays`)) ?? []
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat hari libur.'
  } finally {
    holidayLoading.value = false
  }
}

async function load() {
  loading.value = true
  error.value = ''
  await loadCalendar()
  await loadHolidays()
  loading.value = false
}

function goBack() {
  router.push({ name: 'core.schedule.kalender' })
}

function prevMonth() {
  currentMonth.value = currentMonth.value > 1 ? currentMonth.value - 1 : 12
}

function nextMonth() {
  currentMonth.value = currentMonth.value < 12 ? currentMonth.value + 1 : 1
}

function openHoliday(holiday) {
  form.item = holiday
  form.errors = {}
  form.open = true
}

function openDay(day) {
  const holiday = holidayForDay(day)
  if (holiday) {
    if (canUpdate('schedule.calendar')) openHoliday(holiday)
    return
  }
  if (!canCreate('schedule.calendar')) return
  openHoliday({
    date: dateForDay(day),
    name: '',
    type: 'nasional',
    description: '',
  })
}

function openCreateHoliday() {
  if (!calendar.value) return
  openHoliday({
    date: `${calendar.value.year}-${pad(currentMonth.value)}-01`,
    name: '',
    type: 'nasional',
    description: '',
  })
}

async function saveHoliday(payload) {
  form.saving = true
  form.errors = {}
  try {
    if (form.item?.id) {
      await api.put(`/core/schedule/calendars/${calendarID.value}/holidays/${form.item.id}`, payload)
      toast.success('Hari libur berhasil diperbarui.')
    } else {
      await api.post(`/core/schedule/calendars/${calendarID.value}/holidays`, payload)
      toast.success('Hari libur berhasil ditambahkan.')
    }
    form.open = false
    await Promise.all([loadCalendar(), loadHolidays()])
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan hari libur.')
  } finally {
    form.saving = false
  }
}

function askDelete(holiday) {
  confirm.row = holiday
  confirm.open = true
}

async function doDelete() {
  if (!confirm.row) return
  confirm.saving = true
  try {
    await api.delete(`/core/schedule/calendars/${calendarID.value}/holidays/${confirm.row.id}`)
    toast.success('Hari libur berhasil dihapus.')
    confirm.open = false
    await Promise.all([loadCalendar(), loadHolidays()])
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus hari libur.')
  } finally {
    confirm.saving = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <div class="dm-detail-head">
      <div class="dm-detail-head__left">
        <UiButton variant="ghost" size="sm" title="Kembali" @click="goBack">
          <UiIcon name="bx-arrow-back" />
          <span>Kembali</span>
        </UiButton>
        <div>
          <h1 class="ui-page-title">{{ calendar?.name || 'Kalender' }}</h1>
          <p class="ui-page-sub">Tahun Kalender: {{ calendar?.year || '—' }}</p>
        </div>
      </div>
      <UiActionButton
        v-if="canCreate('schedule.calendar') && calendar"
        resource="schedule.calendar"
        action="create"
        icon="bx-plus"
        label="Tambah Hari Libur"
        size="sm"
        @click="openCreateHoliday"
      />
    </div>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat kalender">
      <div class="dom-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="load">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <div v-if="loading" class="dm-detail-layout">
      <UiCard><span class="ui-skeleton" style="width: 100%; height: 320px" /></UiCard>
      <UiCard><span class="ui-skeleton" style="width: 100%; height: 320px" /></UiCard>
    </div>

    <div v-else-if="calendar" class="dm-detail-layout">
      <UiCard class="dm-month-card">
        <div class="dm-month-head">
          <div class="dm-month-nav">
            <UiButton variant="secondary" size="sm" icon-only title="Bulan sebelumnya" @click="prevMonth">
              <UiIcon name="bx-chevron-left" />
            </UiButton>
            <span class="dm-month-title">{{ monthLabel }}</span>
            <UiButton variant="secondary" size="sm" icon-only title="Bulan berikutnya" @click="nextMonth">
              <UiIcon name="bx-chevron-right" />
            </UiButton>
          </div>
          <div class="dm-legend">
            <span><i class="dm-legend__dot is-nasional" /> Nasional</span>
            <span><i class="dm-legend__dot is-cuti" /> Cuti Bersama</span>
            <span><i class="dm-legend__dot is-perusahaan" /> Perusahaan</span>
            <span><i class="dm-legend__dot is-half" /> Setengah hari</span>
          </div>
        </div>

        <div class="dm-weekdays">
          <span v-for="label in weekdayLabels" :key="label" :class="{ 'is-sunday': label === 'Min' }">{{ label }}</span>
        </div>

        <div class="dm-month-grid">
          <div v-for="n in firstDayOffset" :key="`pad-${n}`" class="dm-day dm-day--empty" />
          <button
            v-for="day in daysInMonth"
            :key="day"
            type="button"
            class="dm-day"
            :class="dayClasses(day)"
            @click="openDay(day)"
          >
            <span class="dm-day__num">{{ day }}</span>
            <span v-if="holidayForDay(day)" class="dm-day__label">{{ holidayForDay(day).name }}</span>
          </button>
        </div>
      </UiCard>

      <UiCard flush class="dm-holiday-card">
        <template #title>Hari Libur Terdaftar</template>
        <template #actions>
          <span class="ui-text-xs">{{ holidays.length }} Hari Libur</span>
        </template>

        <div class="dm-holiday-list">
          <div v-for="holiday in sortedHolidays" :key="holiday.id" class="dm-holiday-item">
            <div class="dm-holiday-item__body">
              <span class="dm-holiday-item__date">{{ formatLong(holiday.date) }}</span>
              <span class="dm-holiday-item__name">{{ holiday.name }}</span>
              <span v-if="holiday.description" class="dm-holiday-item__desc">{{ holiday.description }}</span>
              <UiBadge :variant="holiday.type === 'nasional' ? 'danger' : holiday.type === 'cuti_bersama' ? 'warning' : 'info'">
                {{ typeLabels[holiday.type] || holiday.type }}
              </UiBadge>
            </div>
            <div class="dm-holiday-item__actions">
              <UiActionButton
                v-if="canUpdate('schedule.calendar')"
                resource="schedule.calendar"
                action="update"
                icon="bx-pencil"
                icon-only
                size="sm"
                variant="ghost"
                title="Edit hari libur"
                @click="openHoliday(holiday)"
              />
              <UiActionButton
                v-if="canDelete('schedule.calendar')"
                resource="schedule.calendar"
                action="delete"
                icon="bx-trash"
                icon-only
                size="sm"
                variant="ghost"
                title="Hapus hari libur"
                @click="askDelete(holiday)"
              />
            </div>
          </div>

          <p v-if="!holidayLoading && sortedHolidays.length === 0" class="dm-empty-list">
            Belum ada hari libur terdaftar di kalender ini.
          </p>
        </div>
      </UiCard>
    </div>

    <HolidayFormModal
      :open="form.open"
      :item="form.item"
      :calendar="calendar"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="saveHoliday"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus Hari Libur"
      :message="confirm.row ? `Yakin ingin menghapus hari libur '${confirm.row.name}'?` : ''"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>
