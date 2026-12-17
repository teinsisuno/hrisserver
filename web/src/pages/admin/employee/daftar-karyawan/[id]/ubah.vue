<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { api } from '@/lib/api'
import { formatDateShort, initials as nameInitials } from '@/lib/format'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const toast = useToast()

const loading = ref(true)
const saving = ref(false)
const error = ref('')
const errors = ref({})
const options = ref({ references: {} })
const photo = ref(null)
const hasPhoto = ref(false)
const photoBust = ref(Date.now())
const detail = ref(null)

const form = reactive({
  employee: { employee_code: '', nip: '', nik: '', name: '' },
  profile: {
    gender: '', place_of_birth: '', date_of_birth: '', religion: '', blood_type: '',
    marital_status: '', address: '', postal_code: '', phone: '', email: '', npwp: '',
    ptkp: '', bpjs_ketenagakerjaan: '', bpjs_kesehatan: '', bank_name: '',
    bank_account_number: '', bank_account_name: '', bank_cabang: '',
  },
})

const employeeID = Number(route.params.id)
const references = computed(() => options.value.references ?? {})
const refOptions = (group) =>
  (references.value[group] ?? []).map((item) => ({ value: item.code, label: item.label }))
const fieldError = (field) => errors.value[field] ?? ''
const employeeInitials = computed(() => nameInitials(form.employee.name))

// Data lama menyimpan label referensi (mis. "Islam", "TK/0") alih-alih kode.
// Cocokkan ke kode yang sah agar pilihan tampil di dropdown dan tersimpan rapi.
const REFERENCE_FIELDS = ['gender', 'religion', 'blood_type', 'marital_status', 'ptkp', 'bank_name']
function normalizeReference(group, value) {
  if (!value) return ''
  const items = references.value[group] ?? []
  const lower = String(value).trim().toLowerCase()
  const match = items.find((item) => String(item.code).toLowerCase() === lower)
    ?? items.find((item) => String(item.label).trim().toLowerCase() === lower)
  return match ? match.code : value
}

const referenceLabel = (group, code) => {
  if (!code) return '—'
  const entries = references.value[group] ?? []
  const lower = String(code).trim().toLowerCase()
  const item = entries.find((entry) => entry.code === code)
    ?? entries.find((entry) => String(entry.code).toLowerCase() === lower)
    ?? entries.find((entry) => String(entry.label).trim().toLowerCase() === lower)
  return item?.label ?? code
}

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

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [data, opts] = await Promise.all([
      api.get(`/core/employees/${employeeID}`),
      api.get('/core/employees/form-options'),
    ])
    detail.value = data
    options.value = opts
    form.employee = {
      employee_code: data.employee_code ?? '',
      nip: data.nip ?? '',
      nik: data.nik ?? '',
      name: data.name ?? '',
    }
    for (const key of Object.keys(form.profile)) {
      form.profile[key] = data.profile?.[key] ?? ''
    }
    for (const field of REFERENCE_FIELDS) {
      form.profile[field] = normalizeReference(field, form.profile[field])
    }
    hasPhoto.value = Boolean(data.has_photo)
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat karyawan.'
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  errors.value = {}
  try {
    await api.put(`/core/employees/${employeeID}`, {
      employee: {
        nip: form.employee.nip.trim() || null,
        nik: form.employee.nik.trim() || null,
        name: form.employee.name.trim(),
      },
      profile: { ...form.profile },
    })
    if (photo.value) {
      const data = new FormData()
      data.append('file', photo.value)
      await api.upload(`/core/employees/${employeeID}/photo`, data)
      photo.value = null
      hasPhoto.value = true
      photoBust.value = Date.now()
    }
    toast.success('Data karyawan diperbarui.')
    router.push(`/admin/employee/daftar-karyawan/detail/${employeeID}`)
  } catch (cause) {
    if (cause?.fields) errors.value = cause.fields
    toast.error(cause?.message || 'Gagal menyimpan karyawan.')
  } finally {
    saving.value = false
  }
}

async function removePhoto() {
  try {
    await api.delete(`/core/employees/${employeeID}/photo`)
    hasPhoto.value = false
    photoBust.value = Date.now()
    toast.success('Foto dihapus.')
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus foto.')
  }
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <UiPageHeader
      :title="detail ? `Edit Karyawan — ${detail.name} (${detail.employee_code})` : 'Edit Karyawan'"
      :subtitle="detail ? `${detail.employee_code} · ${detail.name}` : 'Memuat…'"
    >
      <template #actions>
        <UiButton variant="secondary" size="sm" @click="router.push(`/admin/employee/daftar-karyawan/detail/${employeeID}`)">Kembali</UiButton>
        <UiButton variant="primary" size="sm" :loading="saving" :disabled="loading || Boolean(error)" @click="save">Simpan Perubahan</UiButton>
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat karyawan">{{ error }}</UiAlert>
    <div v-if="loading" class="ui-empty"><div class="ui-spinner" /><p>Memuat data karyawan…</p></div>

    <template v-else-if="!error">
      <div class="dom-profile-grid dom-profile-grid--edit">
        <UiCard class="dom-profile-card">
          <div class="dom-profile-identity">
            <div class="dom-profile-photo">
              <img v-if="hasPhoto" :src="`/api/v1/core/employees/${employeeID}/photo?v=${photoBust}`" :alt="`Foto ${form.employee.name}`" />
              <span v-else>{{ employeeInitials }}</span>
            </div>
            <input
              v-model="form.employee.name"
              class="ui-control dom-profile-name-input"
              :class="{ 'is-invalid': fieldError('name') }"
              placeholder="Nama lengkap"
              aria-label="Nama lengkap"
            />
            <span v-if="fieldError('name')" class="ui-error">{{ fieldError('name') }}</span>
            <p class="dom-profile-meta">{{ form.employee.employee_code }}</p>
            <div class="dom-badge-row">
              <UiBadge v-if="detail?.placement?.employment_status" :variant="detail.placement.employment_status === 'permanent' ? 'success' : 'warning'">
                {{ referenceLabel('employment_status', detail.placement.employment_status) }}
              </UiBadge>
              <UiStatusBadge :active="detail.is_active" />
            </div>
            <div class="dom-profile-photo-actions">
              <UiFileInput v-model="photo" accept="image/jpeg,image/png" :max-size="2 * 1024 * 1024" hint="Ganti foto: JPG/PNG, maksimal 2 MB." />
              <UiButton v-if="hasPhoto" variant="danger-soft" size="sm" @click="removePhoto">Hapus Foto</UiButton>
            </div>
          </div>

          <dl class="dom-detail-list">
            <div class="dom-detail-row">
              <dt>Kode Karyawan</dt>
              <dd class="dom-detail-control">
                <input v-model="form.employee.employee_code" class="ui-control" disabled />
              </dd>
            </div>
            <div class="dom-detail-row">
              <dt class="ui-label-required">NIK</dt>
              <dd class="dom-detail-control">
                <input v-model="form.employee.nik" inputmode="numeric" maxlength="16" class="ui-control" :class="{ 'is-invalid': fieldError('nik') }" />
                <span v-if="fieldError('nik')" class="ui-error">{{ fieldError('nik') }}</span>
              </dd>
            </div>
            <div class="dom-detail-row">
              <dt>NIP</dt>
              <dd class="dom-detail-control">
                <input v-model="form.employee.nip" class="ui-control" :class="{ 'is-invalid': fieldError('nip') }" />
                <span v-if="fieldError('nip')" class="ui-error">{{ fieldError('nip') }}</span>
              </dd>
            </div>
            <div class="dom-detail-row">
              <dt>Telepon</dt>
              <dd class="dom-detail-control">
                <input v-model="form.profile.phone" class="ui-control" :class="{ 'is-invalid': fieldError('phone') }" />
                <span v-if="fieldError('phone')" class="ui-error">{{ fieldError('phone') }}</span>
              </dd>
            </div>
            <div class="dom-detail-row">
              <dt>Email</dt>
              <dd class="dom-detail-control">
                <input v-model="form.profile.email" type="email" class="ui-control" :class="{ 'is-invalid': fieldError('email') }" />
                <span v-if="fieldError('email')" class="ui-error">{{ fieldError('email') }}</span>
              </dd>
            </div>
          </dl>
        </UiCard>

        <div class="dom-profile-sections">
          <UiCard class="dom-profile-section">
            <h3 class="dom-profile-section-title">Data Pribadi</h3>
            <dl class="dom-detail-list">
              <div class="dom-detail-row">
                <dt>Tempat, Tanggal Lahir</dt>
                <dd class="dom-detail-control">
                  <input v-model="form.profile.place_of_birth" class="ui-control" :class="{ 'is-invalid': fieldError('place_of_birth') }" placeholder="Tempat lahir" />
                  <input v-model="form.profile.date_of_birth" type="date" class="ui-control" :class="{ 'is-invalid': fieldError('date_of_birth') }" />
                  <span v-if="fieldError('place_of_birth')" class="ui-error">{{ fieldError('place_of_birth') }}</span>
                  <span v-if="fieldError('date_of_birth')" class="ui-error">{{ fieldError('date_of_birth') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt class="ui-label-required">Jenis Kelamin</dt>
                <dd class="dom-detail-control">
                  <UiSelect v-model="form.profile.gender" :options="refOptions('gender')" placeholder="Pilih" />
                  <span v-if="fieldError('gender')" class="ui-error">{{ fieldError('gender') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Agama</dt>
                <dd class="dom-detail-control">
                  <UiSelect v-model="form.profile.religion" :options="refOptions('religion')" placeholder="Pilih" />
                  <span v-if="fieldError('religion')" class="ui-error">{{ fieldError('religion') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Golongan Darah</dt>
                <dd class="dom-detail-control">
                  <UiSelect v-model="form.profile.blood_type" :options="refOptions('blood_type')" placeholder="Pilih" />
                  <span v-if="fieldError('blood_type')" class="ui-error">{{ fieldError('blood_type') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Status Kawin</dt>
                <dd class="dom-detail-control">
                  <UiSelect v-model="form.profile.marital_status" :options="refOptions('marital_status')" placeholder="Pilih" />
                  <span v-if="fieldError('marital_status')" class="ui-error">{{ fieldError('marital_status') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Alamat</dt>
                <dd class="dom-detail-control">
                  <textarea v-model="form.profile.address" rows="2" class="ui-control ui-textarea" :class="{ 'is-invalid': fieldError('address') }" />
                  <span v-if="fieldError('address')" class="ui-error">{{ fieldError('address') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Kode Pos</dt>
                <dd class="dom-detail-control">
                  <input v-model="form.profile.postal_code" class="ui-control" :class="{ 'is-invalid': fieldError('postal_code') }" />
                  <span v-if="fieldError('postal_code')" class="ui-error">{{ fieldError('postal_code') }}</span>
                </dd>
              </div>
            </dl>
          </UiCard>

          <UiCard class="dom-profile-section">
            <h3 class="dom-profile-section-title">Bank &amp; Pajak</h3>
            <dl class="dom-detail-list">
              <div class="dom-detail-row">
                <dt>NPWP</dt>
                <dd class="dom-detail-control">
                  <input v-model="form.profile.npwp" class="ui-control" :class="{ 'is-invalid': fieldError('npwp') }" />
                  <span v-if="fieldError('npwp')" class="ui-error">{{ fieldError('npwp') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Status PTKP</dt>
                <dd class="dom-detail-control">
                  <UiSelect v-model="form.profile.ptkp" :options="refOptions('ptkp')" placeholder="Pilih" />
                  <span v-if="fieldError('ptkp')" class="ui-error">{{ fieldError('ptkp') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Bank</dt>
                <dd class="dom-detail-control">
                  <UiSelect v-model="form.profile.bank_name" :options="refOptions('bank')" placeholder="Pilih bank" />
                  <input v-model="form.profile.bank_account_number" class="ui-control" :class="{ 'is-invalid': fieldError('bank_account_number') }" placeholder="Nomor rekening" />
                  <span v-if="fieldError('bank_name')" class="ui-error">{{ fieldError('bank_name') }}</span>
                  <span v-if="fieldError('bank_account_number')" class="ui-error">{{ fieldError('bank_account_number') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Nama Pemilik Rekening</dt>
                <dd class="dom-detail-control">
                  <input v-model="form.profile.bank_account_name" class="ui-control" :class="{ 'is-invalid': fieldError('bank_account_name') }" />
                  <span v-if="fieldError('bank_account_name')" class="ui-error">{{ fieldError('bank_account_name') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>Cabang Bank</dt>
                <dd class="dom-detail-control">
                  <input v-model="form.profile.bank_cabang" class="ui-control" :class="{ 'is-invalid': fieldError('bank_cabang') }" />
                  <span v-if="fieldError('bank_cabang')" class="ui-error">{{ fieldError('bank_cabang') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>BPJS Ketenagakerjaan</dt>
                <dd class="dom-detail-control">
                  <input v-model="form.profile.bpjs_ketenagakerjaan" class="ui-control" :class="{ 'is-invalid': fieldError('bpjs_ketenagakerjaan') }" />
                  <span v-if="fieldError('bpjs_ketenagakerjaan')" class="ui-error">{{ fieldError('bpjs_ketenagakerjaan') }}</span>
                </dd>
              </div>
              <div class="dom-detail-row">
                <dt>BPJS Kesehatan</dt>
                <dd class="dom-detail-control">
                  <input v-model="form.profile.bpjs_kesehatan" class="ui-control" :class="{ 'is-invalid': fieldError('bpjs_kesehatan') }" />
                  <span v-if="fieldError('bpjs_kesehatan')" class="ui-error">{{ fieldError('bpjs_kesehatan') }}</span>
                </dd>
              </div>
            </dl>
          </UiCard>

          <UiCard class="dom-profile-section dom-profile-section--wide">
            <h3 class="dom-profile-section-title">Data Kepegawaian</h3>
            <div class="dom-detail-columns">
              <dl class="dom-detail-list">
                <div class="dom-detail-row"><dt>Base Kerja</dt><dd>{{ [detail.placement?.work_base_code, detail.placement?.work_base_name].filter(Boolean).join(' — ') || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Bagian</dt><dd>{{ detail.placement?.department_name || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Jabatan</dt><dd>{{ detail.placement?.position_name || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Status Kepegawaian</dt><dd>{{ referenceLabel('employment_status', detail.placement?.employment_status) }}</dd></div>
                <div class="dom-detail-row"><dt>Tipe Kontrak</dt><dd>{{ referenceLabel('contract_type', detail.placement?.contract_type) }}</dd></div>
              </dl>
              <dl class="dom-detail-list">
                <div class="dom-detail-row"><dt>Siklus Payroll</dt><dd>{{ referenceLabel('payroll_cycle', detail.placement?.payroll_cycle) }}</dd></div>
                <div class="dom-detail-row"><dt>Tanggal Masuk</dt><dd>{{ formatDateShort(detail.placement?.start_date) }}</dd></div>
                <div class="dom-detail-row"><dt>Acuan Masa Kerja</dt><dd>{{ formatDateShort(detail.placement?.tenure_start_date) }}</dd></div>
                <div class="dom-detail-row"><dt>Masa Kerja</dt><dd>{{ tenureLabel(detail.placement?.tenure_start_date || detail.placement?.start_date) || '—' }}</dd></div>
                <div class="dom-detail-row"><dt>Alasan Penempatan</dt><dd>{{ referenceLabel('change_reason', detail.placement?.change_reason) }}</dd></div>
              </dl>
            </div>
            <p class="ui-text-xs dom-form-actions">Penempatan &amp; status tidak diubah dari halaman ini.</p>
          </UiCard>
        </div>
      </div>

      <div class="dom-form-actions dom-inline">
        <UiButton variant="secondary" @click="router.push(`/admin/employee/daftar-karyawan/detail/${employeeID}`)">Batal</UiButton>
        <UiButton variant="primary" :loading="saving" @click="save">Simpan Perubahan</UiButton>
      </div>
    </template>
  </div>
</template>
