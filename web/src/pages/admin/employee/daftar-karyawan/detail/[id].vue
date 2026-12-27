<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { api } from '@/lib/api'
import { downloadFile } from '@/lib/download'
import { formatDateShort, initials as nameInitials } from '@/lib/format'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import ModalPengakhiran from '../../pengelolaan/components/ModalPengakhiran.vue'
import ModalRekrutUlang from '../../pengelolaan/components/ModalRekrutUlang.vue'
import ModalPergerakan from '../../pengelolaan/components/ModalPergerakan.vue'
import ModalKoreksiPeriode from '../../pengelolaan/components/ModalKoreksiPeriode.vue'

const route = useRoute()
const router = useRouter()
const { canUpdate, canCreate, canDelete, canView } = usePermission()
const toast = useToast()

const employeeID = Number(route.params.id)
const loading = ref(true)
const error = ref('')
const detail = ref(null)
const options = ref({ references: {}, family_relations: [], document_types: [] })
const families = ref([])
const documents = ref([])
const histories = ref([])
const terminations = ref([])
const tabLoading = reactive({ keluarga: false, dokumen: false, riwayat: false })
const tabLoaded = reactive({ keluarga: false, dokumen: false, riwayat: false })

const AKSI_PENGAKHIRAN = [
  { key: 'resign', label: 'Resign', type: 'resign', icon: 'bx-log-out' },
  { key: 'fired', label: 'PHK', type: 'fired', icon: 'bx-user-x' },
  { key: 'retirement', label: 'Pensiun', type: 'retirement', icon: 'bx-time-five' },
  { key: 'contract_end', label: 'Habis Kontrak', type: 'contract_end', icon: 'bx-calendar-x' },
  { key: 'death', label: 'Meninggal', type: 'death', icon: 'bx-plus-medical' },
]

const AKSI_PERGERAKAN = [
  { key: 'promotion', label: 'Promosi', reason: 'promotion', icon: 'bx-trending-up' },
  { key: 'demotion', label: 'Demosi', reason: 'demotion', icon: 'bx-trending-down' },
  { key: 'mutation', label: 'Mutasi', reason: 'mutation', icon: 'bx-shuffle' },
  { key: 'rotation', label: 'Rotasi', reason: 'rotation', icon: 'bx-refresh' },
  { key: 'transfer', label: 'Transfer', reason: 'transfer', icon: 'bx-buildings' },
  { key: 'appointment', label: 'Pengangkatan', reason: 'appointment', icon: 'bx-up-arrow-alt' },
]

const terminationModal = reactive({ open: false, type: '' })
const rehireModal = reactive({ open: false })
const movementModal = reactive({ open: false, reason: '' })
const correctionModal = reactive({ open: false, period: null })
const deleteTarget = ref(null)
const deleteSaving = ref(false)
const cancelTarget = ref(null)
const cancelSaving = ref(false)
const terminationMenuOpen = ref(false)

const tabs = computed(() => [
  { key: 'riwayat', label: 'Riwayat Pekerjaan', icon: 'bx-history', count: detail.value?.stats?.histories ?? 0 },
  { key: 'keluarga', label: 'Keluarga', icon: 'bx-group', count: detail.value?.stats?.families ?? 0 },
  { key: 'dokumen', label: 'Dokumen', icon: 'bx-file', count: detail.value?.stats?.documents ?? 0 },
])

const activeTab = computed(() => {
  const raw = route.query.tab
  const value = Array.isArray(raw) ? raw[0] : raw
  return tabs.value.some((tab) => tab.key === value) ? value : 'riwayat'
})

const profile = computed(() => detail.value?.profile ?? {})
const placement = computed(() => detail.value?.placement ?? null)

const employeeInitials = computed(() => nameInitials(detail.value?.name))

const placementSummary = computed(() => {
  const parts = []
  if (placement.value?.position_name) parts.push(placement.value.position_name)
  if (placement.value?.work_base_name) {
    const base = [placement.value.work_base_code, placement.value.work_base_name].filter(Boolean).join(' — ')
    parts.push(base)
  }
  const tenure = tenureLabel(placement.value?.tenure_start_date || placement.value?.start_date)
  if (tenure) parts.push(tenure)
  return parts.join(' · ')
})

const bankLine = computed(() => {
  const bank = referenceLabel('bank', profile.value.bank_name)
  const value = [profile.value.bank_name ? bank : '', profile.value.bank_account_number].filter(Boolean).join(' · ')
  return value || '—'
})

const birthLine = computed(() => {
  const part = [profile.value.place_of_birth, profile.value.date_of_birth ? formatDateShort(profile.value.date_of_birth) : null]
    .filter(Boolean)
    .join(', ')
  return part || '—'
})

function tenureLabel(start) {
  if (!start) return ''
  const from = new Date(start)
  const now = new Date()
  if (Number.isNaN(from.getTime())) return ''
  let years = now.getFullYear() - from.getFullYear()
  let months = now.getMonth() - from.getMonth()
  let days = now.getDate() - from.getDate()
  if (days < 0) {
    months -= 1
    days += new Date(now.getFullYear(), now.getMonth(), 0).getDate()
  }
  if (months < 0) {
    years -= 1
    months += 12
  }
  const parts = []
  if (years > 0) parts.push(`${years} tahun`)
  if (months > 0) parts.push(`${months} bulan`)
  if (days > 0) parts.push(`${days} hari`)
  return parts.join(' ') || '0 hari'
}

const historyColumns = computed(() => {
  const columns = [
    { key: 'work_base', label: 'Base Kerja', sortValue: (row) => row.work_base_name || '' },
    { key: 'position', label: 'Jabatan', sortValue: (row) => row.position_name || '' },
    { key: 'department', label: 'Bagian', sortValue: (row) => row.department_name || '' },
    { key: 'employment', label: 'Status', width: 110, sortValue: (row) => referenceLabel('employment_status', row.employment_status) },
    { key: 'contract_type', label: 'Tipe Kontrak', width: 120, sortValue: (row) => referenceLabel('contract_type', row.contract_type) },
    { key: 'payroll_cycle', label: 'Siklus Payroll', width: 120, sortValue: (row) => referenceLabel('payroll_cycle', row.payroll_cycle) },
    { key: 'start_date', label: 'Mulai', width: 110 },
    { key: 'end_date', label: 'Berakhir', width: 110 },
    { key: 'actual_end', label: 'Actual End', width: 110 },
    { key: 'tenure_start_date', label: 'Acuan Masa Kerja', width: 130 },
    { key: 'change_reason', label: 'Alasan', width: 140, sortValue: (row) => referenceLabel('change_reason', row.change_reason) },
    { key: 'active', label: 'Periode Aktif', width: 110, sortValue: (row) => (row.end_date ? 'Nonaktif' : 'Aktif') },
  ]
  if (canUpdate('employee.movement') || canDelete('employee.movement')) {
    columns.push({ key: 'actions', label: '', width: 96, align: 'center', sortable: false })
  }
  return columns
})

const referenceLabel = (group, code) => {
  if (!code) return '—'
  const entries = group === 'family_relation' ? (options.value.family_relations ?? []) : (options.value.references?.[group] ?? [])
  const lower = String(code).trim().toLowerCase()
  const item = entries.find((entry) => entry.code === code)
    ?? entries.find((entry) => String(entry.code).toLowerCase() === lower)
    ?? entries.find((entry) => String(entry.label).trim().toLowerCase() === lower)
  if (item) return item.label
  if (group === 'employment_status' || group === 'change_reason') {
    const terminationItem = (options.value.references?.termination_type ?? []).find((entry) => entry.code === code)
    if (terminationItem) return terminationItem.label
  }
  return code
}

const latestPeriod = computed(() => histories.value[0] ?? null)
const activeTermination = computed(() => {
  const period = latestPeriod.value
  if (!period || !period.end_date) return null
  return terminations.value.find((row) => row.work_history_id === period.id) ?? null
})
const sudahTetap = computed(() => detail.value?.placement?.employment_status === 'permanent')

function pergerakanDisabled(aksi) {
  if (!detail.value?.is_active) return true
  return aksi.reason === 'appointment' && sudahTetap.value
}

const contractStatus = computed(() => {
  const contract = detail.value?.contract
  if (!contract) return null
  const map = {
    active: { label: 'Berlaku', variant: 'success' },
    expiring_soon: { label: 'Segera berakhir', variant: 'warning' },
    expired: { label: 'Berakhir', variant: 'danger' },
    terminated: { label: 'Dihentikan', variant: 'neutral' },
    draft: { label: 'Draft', variant: 'info' },
  }
  return map[contract.status] ?? { label: contract.status, variant: 'neutral' }
})

async function loadDetail() {
  loading.value = true
  error.value = ''
  try {
    const [data, opts] = await Promise.all([
      api.get(`/core/employees/${employeeID}`),
      api.get('/core/employees/form-options'),
    ])
    detail.value = data
    options.value = opts
    await loadTab(activeTab.value)
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat karyawan.'
  } finally {
    loading.value = false
  }
}

async function loadTab(tab) {
  if (!['keluarga', 'dokumen', 'riwayat'].includes(tab)) return
  if (tabLoaded[tab]) return
  tabLoading[tab] = true
  try {
    if (tab === 'keluarga') families.value = await api.get(`/core/employees/${employeeID}/families`)
    if (tab === 'dokumen') documents.value = await api.get(`/core/employees/${employeeID}/documents`)
    if (tab === 'riwayat') {
      const requests = [api.get(`/core/employees/${employeeID}/work-histories`)]
      requests.push(canView('employee.termination')
        ? api.get(`/core/employees/${employeeID}/terminations`)
        : Promise.resolve([]))
      const [historyRows, terminationRows] = await Promise.all(requests)
      histories.value = historyRows
      terminations.value = terminationRows
    }
    tabLoaded[tab] = true
  } catch (cause) {
    toast.error(cause?.message || 'Gagal memuat data karyawan.')
  } finally {
    tabLoading[tab] = false
  }
}

watch(activeTab, (tab) => loadTab(tab))

async function refreshEmployee() {
  try {
    const [data, opts] = await Promise.all([
      api.get(`/core/employees/${employeeID}`),
      api.get('/core/employees/form-options'),
    ])
    detail.value = data
    options.value = opts
  } catch {
    // Data lama dibiarkan tampil; kegagalan muat ulang sudah ditangani aksi.
  }
}

async function reloadRiwayat() {
  tabLoaded.riwayat = true
  const requests = [api.get(`/core/employees/${employeeID}/work-histories`)]
  requests.push(canView('employee.termination')
    ? api.get(`/core/employees/${employeeID}/terminations`)
    : Promise.resolve([]))
  try {
    const [historyRows, terminationRows] = await Promise.all(requests)
    histories.value = historyRows
    terminations.value = terminationRows
  } catch (cause) {
    toast.error(cause?.message || 'Gagal memuat ulang riwayat pekerjaan.')
  }
}

async function refreshAfterChange() {
  await Promise.all([refreshEmployee(), reloadRiwayat()])
}

function openTermination(aksi) {
  terminationMenuOpen.value = false
  terminationModal.type = aksi.type
  terminationModal.open = true
}

async function onTerminationSuccess() {
  terminationModal.open = false
  terminationModal.type = ''
  await refreshAfterChange()
}

function openRehire() {
  rehireModal.open = true
}

async function onRehireSuccess() {
  rehireModal.open = false
  await refreshAfterChange()
}

function openMovement(aksi) {
  movementModal.reason = aksi.reason
  movementModal.open = true
}

async function onMovementSuccess() {
  movementModal.open = false
  movementModal.reason = ''
  await refreshAfterChange()
}

function openCorrection(period) {
  correctionModal.period = period
  correctionModal.open = true
}

async function onCorrectionSuccess() {
  correctionModal.open = false
  correctionModal.period = null
  await refreshAfterChange()
}

async function confirmDeletePeriod() {
  if (!deleteTarget.value) return
  deleteSaving.value = true
  try {
    await api.delete(`/core/employees/${employeeID}/work-histories/${deleteTarget.value.id}`)
    toast.success('Periode kerja berhasil dihapus.')
    deleteTarget.value = null
    await refreshAfterChange()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus periode kerja.')
  } finally {
    deleteSaving.value = false
  }
}

async function confirmCancelTermination() {
  if (!cancelTarget.value) return
  cancelSaving.value = true
  try {
    await api.delete(`/core/employee-terminations/${cancelTarget.value.id}`)
    toast.success('Pengakhiran dibatalkan.')
    cancelTarget.value = null
    await refreshAfterChange()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal membatalkan pengakhiran.')
  } finally {
    cancelSaving.value = false
  }
}

const deleteMessage = computed(() => {
  if (!deleteTarget.value) return ''
  const start = formatDateShort(deleteTarget.value.start_date)
  const end = deleteTarget.value.end_date ? formatDateShort(deleteTarget.value.end_date) : 'berjalan'
  return `Hapus periode ${start} – ${end}? Periode yang sudah punya kontrak, pengakhiran, atau payroll akan ditolak server.`
})

const cancelMessage = computed(() => {
  if (!cancelTarget.value) return ''
  return `Batalkan pengakhiran ${cancelTarget.value.termination_type_label ?? ''} efektif ${formatDateShort(cancelTarget.value.effective_date)}? Karyawan kembali berstatus aktif dan periode terakhirnya dibuka menjadi periode berjalan. Catatan pengakhirannya dihapus (masih bisa dipulihkan dari database).`
})

/* ------------------------------------------------------------- keluarga -- */

const family = reactive({ open: false, item: null, saving: false, errors: {}, form: emptyFamily() })

function emptyFamily() {
  return {
    relation: 'child', name: '', gender: '', nik: '', date_of_birth: '',
    education: '', occupation: '', is_dependent: true, is_emergency_contact: false,
    emergency_phone: '',
  }
}

function openFamily(item = null) {
  family.item = item
  family.errors = {}
  family.form = item
    ? {
        relation: item.relation, name: item.name, gender: item.gender ?? '', nik: item.nik ?? '',
        date_of_birth: item.date_of_birth ?? '', education: item.education ?? '',
        occupation: item.occupation ?? '', is_dependent: item.is_dependent,
        is_emergency_contact: item.is_emergency_contact, emergency_phone: item.emergency_phone ?? '',
      }
    : emptyFamily()
  family.open = true
}

async function saveFamily() {
  family.saving = true
  family.errors = {}
  try {
    if (family.item) {
      const updated = await api.put(`/core/employees/${employeeID}/families/${family.item.id}`, family.form)
      const index = families.value.findIndex((row) => row.id === family.item.id)
      if (index >= 0) families.value[index] = updated
    } else {
      const created = await api.post(`/core/employees/${employeeID}/families`, family.form)
      families.value.push(created)
    }
    detail.value.stats.families = families.value.length
    family.open = false
    toast.success('Data keluarga disimpan.')
  } catch (cause) {
    if (cause?.fields) family.errors = cause.fields
    toast.error(cause?.message || 'Gagal menyimpan keluarga.')
  } finally {
    family.saving = false
  }
}

const familyConfirm = reactive({ open: false, item: null, saving: false })

async function removeFamily() {
  if (!familyConfirm.item) return
  familyConfirm.saving = true
  try {
    await api.delete(`/core/employees/${employeeID}/families/${familyConfirm.item.id}`)
    families.value = families.value.filter((row) => row.id !== familyConfirm.item.id)
    detail.value.stats.families = families.value.length
    familyConfirm.open = false
    toast.success('Anggota keluarga dihapus.')
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus keluarga.')
  } finally {
    familyConfirm.saving = false
  }
}

/* ------------------------------------------------------------- dokumen -- */

const document = reactive({ open: false, saving: false, errors: {}, file: null, form: emptyDocument() })

function emptyDocument() {
  return { document_type: 'ktp', title: '', document_number: '', description: '', issue_date: '', expiry_date: '', issued_by: '' }
}

function openDocument() {
  document.errors = {}
  document.file = null
  document.form = emptyDocument()
  document.open = true
}

async function saveDocument() {
  if (!document.file) {
    document.errors = { file: 'Berkas dokumen wajib dipilih.' }
    return
  }
  if (!document.form.title.trim()) {
    document.errors = { title: 'Judul dokumen wajib diisi.' }
    return
  }
  document.saving = true
  document.errors = {}
  try {
    const data = new FormData()
    data.append('file', document.file)
    for (const [key, value] of Object.entries(document.form)) {
      if (value !== '') data.append(key, value)
    }
    const created = await api.upload(`/core/employees/${employeeID}/documents`, data)
    documents.value.unshift(created)
    detail.value.stats.documents = documents.value.length
    document.open = false
    toast.success('Dokumen diunggah.')
  } catch (cause) {
    if (cause?.fields) document.errors = cause.fields
    toast.error(cause?.message || 'Gagal mengunggah dokumen.')
  } finally {
    document.saving = false
  }
}

const documentConfirm = reactive({ open: false, item: null, saving: false })

async function removeDocument() {
  if (!documentConfirm.item) return
  documentConfirm.saving = true
  try {
    await api.delete(`/core/employees/${employeeID}/documents/${documentConfirm.item.id}`)
    documents.value = documents.value.filter((row) => row.id !== documentConfirm.item.id)
    detail.value.stats.documents = documents.value.length
    documentConfirm.open = false
    toast.success('Dokumen dihapus.')
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus dokumen.')
  } finally {
    documentConfirm.saving = false
  }
}

async function download(documentRow) {
  try {
    await downloadFile(`/core/employees/${employeeID}/documents/${documentRow.id}/berkas`, documentRow.file_name)
  } catch (cause) {
    toast.error(cause?.message || 'Gagal mengunduh dokumen.')
  }
}

onMounted(loadDetail)
</script>

<template>
  <div class="ui-page" @click="terminationMenuOpen = false">
    <UiPageHeader title="Profil Karyawan" :subtitle="detail ? `${detail.employee_code} · ${detail.name}` : 'Memuat…'">
      <template #actions>
        <UiButton variant="secondary" size="sm" @click="router.push('/admin/employee/daftar-karyawan')">Kembali</UiButton>
        <UiActionButton
          v-if="canUpdate('employee')"
          resource="employee"
          action="update"
          icon="bx-edit"
          label="Ubah"
          size="sm"
          @click="router.push(`/admin/employee/daftar-karyawan/${employeeID}/ubah`)"
        />
        <div
          v-if="detail && canCreate('employee.termination') && detail.is_active && !activeTermination"
          class="ui-pop-anchor"
          @click.stop
        >
          <UiActionButton
            resource="employee.termination"
            action="create"
            icon="bx-log-out"
            label="Pengakhiran"
            variant="danger"
            size="sm"
            @click="terminationMenuOpen = !terminationMenuOpen"
          />
          <div class="ui-pop ui-pop--right ui-pop--w-sm" :class="{ 'is-open': terminationMenuOpen }">
            <div class="ui-menu__label">Pengakhiran masa kerja</div>
            <button
              v-for="aksi in AKSI_PENGAKHIRAN"
              :key="aksi.key"
              type="button"
              class="ui-menu__item is-danger"
              @click="openTermination(aksi)"
            >
              <UiIcon :name="aksi.icon" />
              {{ aksi.label }}
            </button>
          </div>
        </div>
        <UiActionButton
          v-if="detail && !detail.is_active && canCreate('employee.movement') && canCreate('employee.contract') && canView('employee')"
          resource="employee.movement"
          action="create"
          icon="bx-user-plus"
          label="Rekrut Ulang"
          size="sm"
          @click="openRehire"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat karyawan">{{ error }}</UiAlert>
    <div v-if="loading" class="ui-empty"><div class="ui-spinner" /><p>Memuat profil karyawan…</p></div>

    <template v-else-if="detail">
      <div class="dom-profile-grid">
        <UiCard class="dom-profile-card">
          <div class="dom-profile-identity">
            <div class="dom-profile-photo">
              <img v-if="detail.has_photo" :src="`/api/v1/core/employees/${employeeID}/photo`" :alt="`Foto ${detail.name}`" />
              <span v-else>{{ employeeInitials }}</span>
            </div>
            <p class="dom-profile-name">{{ detail.name }}</p>
            <p class="dom-profile-meta">{{ detail.employee_code }}</p>
            <div class="dom-badge-row">
              <UiBadge v-if="placement?.employment_status" :variant="placement.employment_status === 'permanent' ? 'success' : 'warning'">
                {{ referenceLabel('employment_status', placement.employment_status) }}
              </UiBadge>
              <UiStatusBadge :active="detail.is_active" />
            </div>
            <p v-if="placementSummary" class="dom-profile-summary">{{ placementSummary }}</p>
          </div>

          <dl class="dom-detail-list">
            <div class="dom-detail-row"><dt>Kode Karyawan</dt><dd>{{ detail.employee_code || '—' }}</dd></div>
            <div class="dom-detail-row"><dt>NIK</dt><dd>{{ detail.nik || '—' }}</dd></div>
            <div class="dom-detail-row"><dt>NIP</dt><dd>{{ detail.nip || '—' }}</dd></div>
            <div class="dom-detail-row"><dt>Telepon</dt><dd>{{ profile.phone || '—' }}</dd></div>
            <div class="dom-detail-row"><dt>Email</dt><dd>{{ profile.email || '—' }}</dd></div>
          </dl>
        </UiCard>

        <div class="dom-profile-sections">
          <UiCard class="dom-profile-section">
            <h3 class="dom-profile-section-title">Data Pribadi</h3>
            <dl class="dom-detail-list">
              <div class="dom-detail-row"><dt>Tempat, Tanggal Lahir</dt><dd>{{ birthLine }}</dd></div>
              <div class="dom-detail-row"><dt>Jenis Kelamin</dt><dd>{{ referenceLabel('gender', profile.gender) }}</dd></div>
              <div class="dom-detail-row"><dt>Agama</dt><dd>{{ referenceLabel('religion', profile.religion) }}</dd></div>
              <div class="dom-detail-row"><dt>Golongan Darah</dt><dd>{{ referenceLabel('blood_type', profile.blood_type) }}</dd></div>
              <div class="dom-detail-row"><dt>Status Kawin</dt><dd>{{ referenceLabel('marital_status', profile.marital_status) }}</dd></div>
              <div class="dom-detail-row"><dt>Alamat</dt><dd>{{ profile.address || '—' }}</dd></div>
              <div class="dom-detail-row"><dt>Kode Pos</dt><dd>{{ profile.postal_code || '—' }}</dd></div>
            </dl>
          </UiCard>

          <UiCard class="dom-profile-section">
            <h3 class="dom-profile-section-title">Bank &amp; Pajak</h3>
            <dl class="dom-detail-list">
              <div class="dom-detail-row"><dt>NPWP</dt><dd>{{ profile.npwp || '—' }}</dd></div>
              <div class="dom-detail-row"><dt>Status PTKP</dt><dd>{{ referenceLabel('ptkp', profile.ptkp) }}</dd></div>
              <div class="dom-detail-row"><dt>Bank</dt><dd>{{ bankLine }}</dd></div>
              <div class="dom-detail-row"><dt>Nama Pemilik Rekening</dt><dd>{{ profile.bank_account_name || '—' }}</dd></div>
              <div class="dom-detail-row"><dt>Cabang Bank</dt><dd>{{ profile.bank_cabang || '—' }}</dd></div>
              <div class="dom-detail-row"><dt>BPJS Ketenagakerjaan</dt><dd>{{ profile.bpjs_ketenagakerjaan || '—' }}</dd></div>
              <div class="dom-detail-row"><dt>BPJS Kesehatan</dt><dd>{{ profile.bpjs_kesehatan || '—' }}</dd></div>
            </dl>
          </UiCard>

          <UiCard class="dom-profile-section dom-profile-section--wide">
            <h3 class="dom-profile-section-title">Data Kepegawaian</h3>
            <div class="dom-detail-columns">
              <dl class="dom-detail-list">
                <div class="dom-detail-row"><dt>Base Kerja</dt><dd>{{ [placement?.work_base_code, placement?.work_base_name].filter(Boolean).join(' — ') || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Bagian</dt><dd>{{ placement?.department_name || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Jabatan</dt><dd>{{ placement?.position_name || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Status Kepegawaian</dt><dd>{{ referenceLabel('employment_status', placement?.employment_status) }}</dd></div>
                <div class="dom-detail-row"><dt>Tipe Kontrak</dt><dd>{{ referenceLabel('contract_type', placement?.contract_type) }}</dd></div>
              </dl>
              <dl class="dom-detail-list">
                <div class="dom-detail-row"><dt>Siklus Payroll</dt><dd>{{ referenceLabel('payroll_cycle', placement?.payroll_cycle) }}</dd></div>
                <div class="dom-detail-row"><dt>Tanggal Masuk</dt><dd>{{ formatDateShort(placement?.start_date) }}</dd></div>
                <div class="dom-detail-row"><dt>Acuan Masa Kerja</dt><dd>{{ formatDateShort(placement?.tenure_start_date) }}</dd></div>
                <div class="dom-detail-row"><dt>Masa Kerja</dt><dd>{{ tenureLabel(placement?.tenure_start_date || placement?.start_date) || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Alasan Penempatan</dt><dd>{{ referenceLabel('change_reason', placement?.change_reason) }}</dd></div>
              </dl>
            </div>
          </UiCard>
        </div>
      </div>

      <UiTabs :tabs="tabs" :model-value="activeTab" @update:model-value="(value) => router.replace({ query: { ...route.query, tab: value } })" />

      <UiCard v-if="activeTab === 'keluarga'">
        <div class="ui-table-toolbar">
          <span class="ui-text-sm">Keluarga & tanggungan</span>
          <span class="ui-table-toolbar__spacer" />
          <UiActionButton v-if="canCreate('employee.family')" resource="employee.family" action="create" icon="bx-plus" label="Tambah" size="sm" @click="openFamily()" />
        </div>
        <div v-if="tabLoading.keluarga" class="ui-empty"><div class="ui-spinner" /></div>
        <UiDataTable
          v-else
          :columns="[
            { key: 'name', label: 'Nama' },
            { key: 'relation', label: 'Hubungan', width: 130, sortValue: (row) => referenceLabel('family_relation', row.relation) },
            { key: 'gender', label: 'L/P', width: 70, align: 'center' },
            { key: 'date_of_birth', label: 'Lahir', width: 130 },
            { key: 'dependent', label: 'Tanggungan', width: 110, align: 'center', sortValue: (row) => (row.is_dependent ? 1 : 0) },
            { key: 'actions', label: '', width: 92, align: 'center', sortable: false },
          ]"
          :rows="families"
          empty-text="Belum ada data keluarga."
        >
          <template #cell:relation="{ row }">{{ referenceLabel('family_relation', row.relation) || row.relation }}</template>
          <template #cell:date_of_birth="{ row }">{{ formatDateShort(row.date_of_birth) }}</template>
          <template #cell:dependent="{ row }">{{ row.is_dependent ? 'Ya' : 'Tidak' }}</template>
          <template #cell:actions="{ row }">
            <div class="dom-row-actions">
              <UiActionButton v-if="canUpdate('employee.family')" resource="employee.family" action="update" icon="bx-edit" icon-only size="sm" variant="ghost" @click="openFamily(row)" />
              <UiActionButton v-if="canDelete('employee.family')" resource="employee.family" action="delete" icon="bx-trash" icon-only size="sm" variant="ghost" @click="familyConfirm.item = row; familyConfirm.open = true" />
            </div>
          </template>
        </UiDataTable>
      </UiCard>

      <UiCard v-else-if="activeTab === 'dokumen'">
        <div class="ui-table-toolbar">
          <span class="ui-text-sm">Dokumen karyawan (privat)</span>
          <span class="ui-table-toolbar__spacer" />
          <UiActionButton v-if="canCreate('employee.document')" resource="employee.document" action="create" icon="bx-upload" label="Unggah dokumen" size="sm" @click="openDocument" />
        </div>
        <div v-if="tabLoading.dokumen" class="ui-empty"><div class="ui-spinner" /></div>
        <UiDataTable
          v-else
          :columns="[
            { key: 'title', label: 'Judul' },
            { key: 'document_type', label: 'Jenis', width: 130 },
            { key: 'file_name', label: 'Berkas' },
            { key: 'issue_date', label: 'Terbit', width: 120 },
            { key: 'expiry_date', label: 'Berakhir', width: 120 },
            { key: 'actions', label: '', width: 120, align: 'center', sortable: false },
          ]"
          :rows="documents"
          empty-text="Belum ada dokumen."
        >
          <template #cell:document_type="{ row }">{{ row.document_type }}</template>
          <template #cell:issue_date="{ row }">{{ formatDateShort(row.issue_date) }}</template>
          <template #cell:expiry_date="{ row }">{{ formatDateShort(row.expiry_date) }}</template>
          <template #cell:actions="{ row }">
            <div class="dom-row-actions">
              <UiButton variant="ghost" size="sm" icon-only title="Unduh" @click="download(row)"><UiIcon name="bx-download" /></UiButton>
              <UiActionButton v-if="canDelete('employee.document')" resource="employee.document" action="delete" icon="bx-trash" icon-only size="sm" variant="ghost" @click="documentConfirm.item = row; documentConfirm.open = true" />
            </div>
          </template>
        </UiDataTable>
      </UiCard>

      <UiCard v-else-if="activeTab === 'riwayat'">
        <div v-if="activeTermination" class="dom-termination-banner">
          <div class="dom-termination-banner__body">
            <UiIcon name="bx-log-out" />
            <div>
              <p class="ui-cell-strong">
                Pengakhiran kerja tercatat: {{ activeTermination.termination_type_label || activeTermination.termination_type }}
              </p>
              <p class="ui-text-xs">
                Efektif {{ formatDateShort(activeTermination.effective_date) }} (hari kerja terakhir) — periode terakhir tertutup pada tanggal itu sehingga karyawan berstatus nonaktif.
                <span v-if="activeTermination.reason">Alasan: {{ activeTermination.reason }}.</span>
              </p>
            </div>
          </div>
          <UiActionButton
            v-if="canDelete('employee.termination')"
            resource="employee.termination"
            action="delete"
            icon="bx-undo"
            label="Batalkan Pengakhiran"
            variant="secondary"
            size="sm"
            @click="cancelTarget = activeTermination"
          />
        </div>

        <div class="ui-table-toolbar">
          <span class="ui-text-sm">Riwayat Pekerjaan ({{ histories.length }} periode)</span>
          <span class="ui-table-toolbar__spacer" />
          <div v-if="canCreate('employee.movement')" class="dom-inline">
            <UiButton
              v-for="aksi in AKSI_PERGERAKAN"
              :key="aksi.key"
              variant="secondary"
              size="sm"
              :disabled="pergerakanDisabled(aksi)"
              :title="aksi.reason === 'appointment' && sudahTetap
                ? 'Status karyawan ini sudah Tetap — tidak ada pengangkatan yang tersedia.'
                : undefined"
              @click="openMovement(aksi)"
            >
              <UiIcon :name="aksi.icon" />
              {{ aksi.label }}
            </UiButton>
          </div>
        </div>

        <div v-if="tabLoading.riwayat" class="ui-empty"><div class="ui-spinner" /></div>
        <UiDataTable
          v-else
          :columns="historyColumns"
          :rows="histories"
          empty-text="Belum ada riwayat pekerjaan."
        >
          <template #cell:work_base="{ row }">{{ row.work_base_name || '—' }}</template>
          <template #cell:position="{ row }">{{ row.position_name || '—' }}</template>
          <template #cell:department="{ row }">{{ row.department_name || '—' }}</template>
          <template #cell:employment="{ row }">
            <UiBadge :variant="row.employment_status === 'permanent' ? 'success' : row.employment_status === 'contract' ? 'warning' : 'neutral'">
              {{ referenceLabel('employment_status', row.employment_status) || '—' }}
            </UiBadge>
          </template>
          <template #cell:contract_type="{ row }">{{ referenceLabel('contract_type', row.contract_type) }}</template>
          <template #cell:payroll_cycle="{ row }">{{ referenceLabel('payroll_cycle', row.payroll_cycle) }}</template>
          <template #cell:start_date="{ row }">{{ formatDateShort(row.start_date) }}</template>
          <template #cell:end_date="{ row }">{{ row.end_date ? formatDateShort(row.end_date) : 'Berjalan' }}</template>
          <template #cell:actual_end="{ row }">{{ row.actual_end ? formatDateShort(row.actual_end) : '—' }}</template>
          <template #cell:tenure_start_date="{ row }">{{ formatDateShort(row.tenure_start_date) }}</template>
          <template #cell:change_reason="{ row }">{{ referenceLabel('change_reason', row.change_reason) }}</template>
          <template #cell:active="{ row }">
            <UiBadge :variant="row.end_date ? 'neutral' : 'success'">{{ row.end_date ? 'Nonaktif' : 'Aktif' }}</UiBadge>
          </template>
          <template #cell:actions="{ row }">
            <div class="dom-row-actions">
              <UiActionButton
                v-if="canUpdate('employee.movement')"
                resource="employee.movement"
                action="update"
                icon="bx-edit"
                icon-only
                size="sm"
                variant="ghost"
                title="Koreksi periode"
                @click="openCorrection(row)"
              />
              <UiActionButton
                v-if="canDelete('employee.movement')"
                resource="employee.movement"
                action="delete"
                icon="bx-trash"
                icon-only
                size="sm"
                variant="ghost"
                title="Hapus periode"
                @click="deleteTarget = row"
              />
            </div>
          </template>
        </UiDataTable>
      </UiCard>
    </template>
    <UiModal :open="family.open" :title="family.item ? 'Ubah anggota keluarga' : 'Tambah anggota keluarga'" size="lg" :closeable="!family.saving" @close="family.open = false">
      <div class="ui-form-grid">
        <UiField class="ui-col-6" label="Hubungan" required :error="family.errors.relation">
          <UiSelect v-model="family.form.relation" :options="(options.family_relations ?? []).map((item) => ({ value: item.code, label: item.label }))" />
        </UiField>
        <UiField class="ui-col-6" label="Nama" required :error="family.errors.name">
          <input v-model="family.form.name" class="ui-control" />
        </UiField>
        <UiField class="ui-col-4" label="Jenis kelamin" :error="family.errors.gender">
          <UiSelect v-model="family.form.gender" :options="(options.references?.gender ?? []).map((item) => ({ value: item.code, label: item.label }))" placeholder="Pilih" />
        </UiField>
        <UiField class="ui-col-4" label="NIK" :error="family.errors.nik">
          <input v-model="family.form.nik" class="ui-control" />
        </UiField>
        <UiField class="ui-col-4" label="Tanggal lahir" :error="family.errors.date_of_birth">
          <input v-model="family.form.date_of_birth" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-4" label="Pendidikan" :error="family.errors.education">
          <input v-model="family.form.education" class="ui-control" />
        </UiField>
        <UiField class="ui-col-4" label="Pekerjaan" :error="family.errors.occupation">
          <input v-model="family.form.occupation" class="ui-control" />
        </UiField>
        <UiField class="ui-col-4" label="Telepon darurat" :error="family.errors.emergency_phone">
          <input v-model="family.form.emergency_phone" class="ui-control" />
        </UiField>
        <div class="ui-col-12 dom-inline">
          <label class="dom-switch"><input v-model="family.form.is_dependent" type="checkbox" class="ui-switch" /><span class="dom-switch__title">Tanggungan</span></label>
          <label class="dom-switch"><input v-model="family.form.is_emergency_contact" type="checkbox" class="ui-switch" /><span class="dom-switch__title">Kontak darurat</span></label>
        </div>
      </div>
      <template #footer>
        <UiButton variant="secondary" :disabled="family.saving" @click="family.open = false">Batal</UiButton>
        <UiButton variant="primary" :loading="family.saving" @click="saveFamily">Simpan</UiButton>
      </template>
    </UiModal>

    <UiModal :open="document.open" title="Unggah dokumen" size="lg" :closeable="!document.saving" @close="document.open = false">
      <div class="ui-form-grid">
        <UiField class="ui-col-6" label="Jenis dokumen" required :error="document.errors.document_type">
          <UiSelect v-model="document.form.document_type" :options="(options.document_types ?? []).map((item) => ({ value: item.code, label: item.label }))" />
        </UiField>
        <UiField class="ui-col-6" label="Judul" required :error="document.errors.title">
          <input v-model="document.form.title" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Nomor dokumen" :error="document.errors.document_number">
          <input v-model="document.form.document_number" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Diterbitkan oleh" :error="document.errors.issued_by">
          <input v-model="document.form.issued_by" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Tanggal terbit" :error="document.errors.issue_date">
          <input v-model="document.form.issue_date" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Tanggal berakhir" :error="document.errors.expiry_date">
          <input v-model="document.form.expiry_date" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-12" label="Keterangan" :error="document.errors.description">
          <textarea v-model="document.form.description" rows="2" class="ui-control ui-textarea" />
        </UiField>
        <UiField class="ui-col-12" label="Berkas" required :error="document.errors.file" hint="JPG, PNG, atau PDF; maksimal 10 MB.">
          <UiFileInput v-model="document.file" accept="image/jpeg,image/png,application/pdf" :max-size="10 * 1024 * 1024" />
        </UiField>
      </div>
      <template #footer>
        <UiButton variant="secondary" :disabled="document.saving" @click="document.open = false">Batal</UiButton>
        <UiButton variant="primary" :loading="document.saving" @click="saveDocument">Unggah</UiButton>
      </template>
    </UiModal>

    <UiConfirmDialog
      :open="familyConfirm.open"
      title="Hapus anggota keluarga?"
      :message="familyConfirm.item ? `${familyConfirm.item.name} akan dihapus dari data keluarga.` : ''"
      :loading="familyConfirm.saving"
      @close="familyConfirm.open = false"
      @confirm="removeFamily"
    />
    <UiConfirmDialog
      :open="documentConfirm.open"
      title="Hapus dokumen?"
      :message="documentConfirm.item ? `${documentConfirm.item.title} akan dihapus beserta berkasnya.` : ''"
      :loading="documentConfirm.saving"
      @close="documentConfirm.open = false"
      @confirm="removeDocument"
    />

    <ModalPengakhiran
      :open="terminationModal.open"
      :employee="detail"
      :termination-type="terminationModal.type"
      :options="options"
      @close="terminationModal.open = false"
      @success="onTerminationSuccess"
    />
    <ModalRekrutUlang
      :open="rehireModal.open"
      :employee="detail"
      :options="options"
      @close="rehireModal.open = false"
      @success="onRehireSuccess"
    />
    <ModalPergerakan
      :open="movementModal.open"
      :employee="detail"
      :reason="movementModal.reason"
      :options="options"
      @close="movementModal.open = false"
      @success="onMovementSuccess"
    />
    <ModalKoreksiPeriode
      :open="correctionModal.open"
      :employee-id="employeeID"
      :period="correctionModal.period"
      :options="options"
      @close="correctionModal.open = false"
      @success="onCorrectionSuccess"
    />
    <UiConfirmDialog
      :open="!!deleteTarget"
      title="Hapus periode kerja?"
      :message="deleteMessage"
      confirm-label="Hapus"
      :loading="deleteSaving"
      @close="deleteTarget = null"
      @confirm="confirmDeletePeriod"
    />
    <UiConfirmDialog
      :open="!!cancelTarget"
      title="Batalkan Pengakhiran"
      :message="cancelMessage"
      confirm-label="Batalkan Pengakhiran"
      :danger="false"
      :loading="cancelSaving"
      @close="cancelTarget = null"
      @confirm="confirmCancelTermination"
    />
  </div>
</template>
