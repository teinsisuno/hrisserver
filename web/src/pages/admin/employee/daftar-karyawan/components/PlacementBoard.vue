<script setup>
// Papan penempatan awal. Hanya untuk karyawan yang belum pernah punya work
// base; pemindahan setelah ditempatkan adalah tugas Pengelolaan Karyawan.
import { computed, onMounted, reactive, ref } from 'vue'

import { api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  workBases: { type: Array, default: () => [] },
})

const emit = defineEmits(['saved'])
const { canCreate } = usePermission()
const toast = useToast()

const canMove = computed(() => canCreate('employee.movement'))

const columns = ref([])
const employees = ref([])
const loading = ref(false)
const saving = ref(false)
const search = ref('')
const staged = ref({})
const draggedId = ref(null)
const selectedIds = ref([])
const bulkTarget = ref('')
const confirmOpen = ref(false)

const employeesByKey = computed(() => {
  const grouped = {}
  for (const column of columns.value) grouped[column.key] = []
  const term = search.value.trim().toLowerCase()
  for (const employee of employees.value) {
    if (term) {
      const haystack = [employee.name, employee.employee_code, employee.nip, employee.position_name]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
      if (!haystack.includes(term)) continue
    }
    const key = staged.value[employee.id] ?? employee.placement_key
    if (!grouped[key]) grouped[key] = []
    grouped[key].push(employee)
  }
  return grouped
})

const pending = computed(() =>
  employees.value
    .filter((employee) => (staged.value[employee.id] ?? employee.placement_key) !== employee.placement_key)
    .map((employee) => ({ employee, to: staged.value[employee.id] })),
)

const movable = (employee) => canMove.value && !employee.has_work_base

async function load() {
  loading.value = true
  try {
    const payload = await api.get('/core/employees/placement')
    columns.value = payload?.columns ?? []
    employees.value = payload?.employees ?? []
    staged.value = {}
    selectedIds.value = []
  } catch (cause) {
    toast.error(cause?.message || 'Gagal memuat papan penempatan.')
  } finally {
    loading.value = false
  }
}

function toggle(employee) {
  if (!movable(employee)) return
  const index = selectedIds.value.indexOf(employee.id)
  if (index >= 0) selectedIds.value.splice(index, 1)
  else selectedIds.value.push(employee.id)
}

function onDragStart(employee) {
  if (!movable(employee)) return
  draggedId.value = employee.id
}

function onDrop(column) {
  const sourceId = draggedId.value
  draggedId.value = null
  if (!sourceId || column.key === 'unplaced' || !canMove.value) return
  const moving = selectedIds.value.includes(sourceId) ? [...selectedIds.value] : [sourceId]
  const next = { ...staged.value }
  for (const id of moving) {
    const employee = employees.value.find((item) => item.id === id)
    if (!employee || !movable(employee)) continue
    if (String(employee.placement_key) === String(column.key)) delete next[id]
    else next[id] = column.key
  }
  staged.value = next
}

function applyBulk() {
  if (!bulkTarget.value || bulkTarget.value === 'unplaced') return
  const next = { ...staged.value }
  for (const id of selectedIds.value) {
    const employee = employees.value.find((item) => item.id === id)
    if (!employee || !movable(employee)) continue
    if (String(employee.placement_key) === String(bulkTarget.value)) delete next[id]
    else next[id] = bulkTarget.value
  }
  staged.value = next
  selectedIds.value = []
  bulkTarget.value = ''
}

function cancel() {
  staged.value = {}
  selectedIds.value = []
  toast.info('Perubahan penempatan dibatalkan.')
}

async function save() {
  saving.value = true
  try {
    const changes = pending.value.map((row) => ({
      employee_id: row.employee.id,
      work_base_id: Number(row.to),
    }))
    const result = await api.post('/core/employees/placement', { changes })
    const summary = result?.summary ?? {}
    toast.success(
      `Penempatan disimpan: ${summary.updated ?? 0} diperbarui, ${summary.created ?? 0} dibuat, ${summary.unchanged ?? 0} tetap.`,
    )
    confirmOpen.value = false
    await load()
    emit('saved')
  } catch (cause) {
    const fields = cause?.fields ?? {}
    const first = Object.values(fields)[0]
    toast.error(first || cause?.message || 'Gagal menyimpan penempatan.')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="dom-board-wrap">
    <div class="ui-toolbar dom-board-toolbar">
      <input v-model="search" type="search" class="ui-control ui-table-search" placeholder="Cari nama, NIK, NIP, jabatan…" />
      <span class="ui-table-toolbar__spacer" />
      <template v-if="canMove && selectedIds.length">
        <span class="ui-text-sm">{{ selectedIds.length }} dipilih</span>
        <UiSelect v-model="bulkTarget" :options="columns.filter((c) => c.key !== 'unplaced').map((c) => ({ value: c.key, label: c.name }))" placeholder="Pindahkan ke…" />
        <UiButton variant="secondary" size="sm" :disabled="!bulkTarget" @click="applyBulk">Pindahkan</UiButton>
        <UiButton variant="ghost" size="sm" @click="selectedIds = []">Bersihkan</UiButton>
      </template>
      <UiButton v-if="pending.length" variant="ghost" size="sm" :disabled="saving" @click="cancel">Batalkan</UiButton>
      <UiButton v-if="pending.length" variant="primary" size="sm" :disabled="saving" @click="confirmOpen = true">
        Simpan Perubahan ({{ pending.length }})
      </UiButton>
      <UiButton variant="secondary" size="sm" :loading="loading" @click="load">Muat ulang</UiButton>
    </div>

    <p class="ui-text-xs dom-board-help">
      Geser kartu ke work base tujuan, atau centang beberapa lalu pindahkan sekaligus. Perubahan baru tersimpan setelah menekan Simpan.
    </p>

    <div v-if="loading" class="ui-empty"><div class="ui-spinner" /><p>Memuat papan penempatan…</p></div>
    <div v-else class="dom-board">
      <section
        v-for="column in columns"
        :key="column.key"
        class="dom-board__col"
        @dragover.prevent
        @drop="onDrop(column)"
      >
        <header class="dom-board__head">
          <span>{{ column.name }}</span>
          <span class="ui-badge ui-badge-neutral">{{ (employeesByKey[column.key] || []).length }}</span>
        </header>
        <div class="dom-board__list">
          <p v-if="!(employeesByKey[column.key] || []).length" class="dom-board__empty">
            {{ column.key === 'unplaced' ? 'Semua karyawan sudah ditempatkan' : 'Belum ada karyawan' }}
          </p>
          <article
            v-for="employee in employeesByKey[column.key] || []"
            :key="employee.id"
            class="dom-card"
            :class="{
              'is-staged': staged[employee.id] != null,
              'is-dragging': draggedId === employee.id,
            }"
            :draggable="movable(employee)"
            @dragstart="onDragStart(employee)"
          >
            <input
              v-if="movable(employee)"
              type="checkbox"
              class="ui-checkbox"
              :checked="selectedIds.includes(employee.id)"
              :aria-label="`Pilih ${employee.name}`"
              @change="toggle(employee)"
            />
            <div class="dom-card__body">
              <p class="dom-card__name">{{ employee.name }}</p>
              <p class="dom-card__meta">{{ employee.employee_code }} · {{ employee.position_name || 'Belum berposisi' }}</p>
            </div>
          </article>
        </div>
      </section>
    </div>

    <UiConfirmDialog
      :open="confirmOpen"
      title="Simpan penempatan?"
      :message="`${pending.length} karyawan akan ditempatkan. Penempatan pertama tidak dapat diubah dari papan ini setelah disimpan.`"
      confirm-label="Ya, simpan"
      :loading="saving"
      @close="confirmOpen = false"
      @confirm="save"
    />
  </div>
</template>
