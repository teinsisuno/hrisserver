<script setup>
// Profil cabang: satu baris tabel `branch`. Halaman ini yang membuat dokumen
// resmi (slip, kontrak, surat) punya identitas yang benar.
import { computed, onMounted, reactive, ref } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import BranchLogoCard from './components/BranchLogoCard.vue'
import BranchSignatureCard from './components/BranchSignatureCard.vue'

const { canUpdate } = usePermission()
const toast = useToast()

const loading = ref(true)
const saving = ref(false)
const error = ref('')
const branch = ref(null)
const errors = ref({})
const original = ref(null)

const form = reactive({
  company_name: '',
  name: '',
  timezone: '',
  npwp: '',
  email: '',
  phone: '',
  website: '',
  address: '',
  pic_name: '',
  hr_manager_name: '',
})

// Zona waktu yang lazim dipakai cabang di Indonesia. Nilai dari server selalu
// ikut ditampilkan walaupun di luar daftar ini.
const TIMEZONES = [
  { value: 'Asia/Jakarta', label: 'WIB — Asia/Jakarta' },
  { value: 'Asia/Makassar', label: 'WITA — Asia/Makassar' },
  { value: 'Asia/Jayapura', label: 'WIT — Asia/Jayapura' },
  { value: 'Asia/Singapore', label: 'Asia/Singapore' },
  { value: 'UTC', label: 'UTC' },
]

const timezones = computed(() => {
  const items = [...TIMEZONES]
  if (form.timezone && !items.some((item) => item.value === form.timezone)) {
    items.unshift({ value: form.timezone, label: form.timezone })
  }
  return items
})

const editable = computed(() => canUpdate('branch.profile'))

const snapshot = () =>
  JSON.stringify({
    company_name: form.company_name,
    name: form.name,
    timezone: form.timezone,
    npwp: form.npwp,
    email: form.email,
    phone: form.phone,
    website: form.website,
    address: form.address,
    pic_name: form.pic_name,
    hr_manager_name: form.hr_manager_name,
  })

const dirty = computed(() => original.value !== null && original.value !== snapshot())

const updatedLabel = computed(() => {
  const data = branch.value
  if (!data?.updated_at) return 'Belum pernah diubah sejak migrasi.'
  const by = data.updated_by?.name ? ` oleh ${data.updated_by.name}` : ''
  return `Terakhir diubah ${data.updated_at}${by}.`
})

function apply(data) {
  branch.value = data
  form.company_name = data?.company_name ?? ''
  form.name = data?.name ?? ''
  form.timezone = data?.timezone ?? ''
  form.npwp = data?.npwp ?? ''
  form.email = data?.email ?? ''
  form.phone = data?.phone ?? ''
  form.website = data?.website ?? ''
  form.address = data?.address ?? ''
  form.pic_name = data?.pic_name ?? ''
  form.hr_manager_name = data?.hr_manager_name ?? ''
  errors.value = {}
  original.value = snapshot()
}

function fieldError(name) {
  return errors.value[name] || ''
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    apply(await api.get('/core/setting/branch'))
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat profil cabang.'
  } finally {
    loading.value = false
  }
}

function revert() {
  apply(branch.value)
}

async function save() {
  if (!editable.value || saving.value) return
  saving.value = true
  errors.value = {}
  try {
    const data = await api.put('/core/setting/branch', {
      company_name: form.company_name.trim(),
      name: form.name.trim(),
      timezone: form.timezone,
      npwp: form.npwp.trim(),
      email: form.email.trim(),
      phone: form.phone.trim(),
      website: form.website.trim(),
      address: form.address,
      pic_name: form.pic_name,
      hr_manager_name: form.hr_manager_name,
    })
    apply(data)
    toast.success('Profil cabang disimpan.')
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      errors.value = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan profil cabang.')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <UiPageHeader
      title="Profil Cabang"
      subtitle="Identitas perusahaan, cabang, dan penandatangan yang dipakai dokumen resmi."
    >
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loading" @click="load">
          <UiIcon name="bx-refresh" />
          <span>Muat ulang</span>
        </UiButton>
        <UiActionButton
          resource="branch.profile"
          action="update"
          icon="bx-save"
          label="Simpan profil"
          size="sm"
          :disabled="!dirty || saving"
          @click="save"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat data">
      <div class="iam-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="load">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <UiAlert
      v-if="!loading && branch && !branch.env.matches"
      variant="warning"
      title="Kode cabang tidak cocok dengan .env"
    >
      Tabel branch berisi <strong>{{ branch.code }}</strong>, sedangkan BRANCH_ID berisi
      <strong>{{ branch.env.branch_id }}</strong>. Server menolak start bila keduanya berbeda,
      jadi periksa .env sebelum menyimpan data.
    </UiAlert>

    <UiAlert v-if="!loading && branch && !editable" variant="info" title="Hanya dapat dilihat">
      Role Anda memiliki izin lihat pada profil cabang, tetapi tidak boleh mengubahnya.
    </UiAlert>

    <div v-if="loading" class="set-layout">
      <div class="ui-card">
        <div class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 60%" />
          <span class="ui-skeleton" style="width: 85%" />
          <span class="ui-skeleton" style="width: 45%" />
        </div>
      </div>
      <div class="ui-card">
        <div class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 80%" />
          <span class="ui-skeleton" style="width: 55%" />
        </div>
      </div>
    </div>

    <template v-else-if="branch">
      <div class="set-layout">
        <div class="set-col">
          <UiCard
            title="Identitas perusahaan & cabang"
            description="Badan hukum, unit kerja, kontak, dan penandatangan dokumen."
          >
            <form class="ui-form-grid" @submit.prevent="save">
              <label class="ui-field ui-col-6">
                <span class="ui-label">Kode cabang</span>
                <input :value="branch.code" class="ui-control" disabled />
                <span class="ui-hint">
                  Terikat BRANCH_ID di .env; tidak dapat diubah dari layar.
                </span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label ui-label-required">Nama perusahaan</span>
                <input
                  v-model="form.company_name"
                  name="company_name"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('company_name') }"
                  :disabled="!editable"
                  autocomplete="organization"
                />
                <span v-if="fieldError('company_name')" class="ui-error">
                  {{ fieldError('company_name') }}
                </span>
                <span v-else class="ui-hint">Badan hukum yang tercetak di kop dokumen.</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label ui-label-required">Nama cabang</span>
                <input
                  v-model="form.name"
                  name="name"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('name') }"
                  :disabled="!editable"
                  autocomplete="off"
                />
                <span v-if="fieldError('name')" class="ui-error">{{ fieldError('name') }}</span>
                <span v-else class="ui-hint">Unit kerja cabang ini, mis. KSM MAJALENGKA.</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label">NPWP</span>
                <input
                  v-model="form.npwp"
                  name="npwp"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('npwp') }"
                  :disabled="!editable"
                  inputmode="numeric"
                  placeholder="01.234.567.8-901.000"
                />
                <span v-if="fieldError('npwp')" class="ui-error">{{ fieldError('npwp') }}</span>
                <span v-else class="ui-hint">15 atau 16 angka; titik dan tanda hubung boleh.</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label">Zona waktu</span>
                <select
                  v-model="form.timezone"
                  name="timezone"
                  class="ui-control set-select"
                  :class="{ 'is-invalid': fieldError('timezone') }"
                  :disabled="!editable"
                >
                  <option v-for="zone in timezones" :key="zone.value" :value="zone.value">
                    {{ zone.label }}
                  </option>
                </select>
                <span v-if="fieldError('timezone')" class="ui-error">{{ fieldError('timezone') }}</span>
                <span v-else class="ui-hint">Dipakai untuk jam absensi dan tanggal dokumen.</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label">Email</span>
                <input
                  v-model="form.email"
                  name="email"
                  type="email"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('email') }"
                  :disabled="!editable"
                  autocomplete="email"
                />
                <span v-if="fieldError('email')" class="ui-error">{{ fieldError('email') }}</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label">Telepon</span>
                <input
                  v-model="form.phone"
                  name="phone"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('phone') }"
                  :disabled="!editable"
                  inputmode="tel"
                  autocomplete="tel"
                />
                <span v-if="fieldError('phone')" class="ui-error">{{ fieldError('phone') }}</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label">Situs web</span>
                <input
                  v-model="form.website"
                  name="website"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('website') }"
                  :disabled="!editable"
                  placeholder="https://contoh.co.id"
                  autocomplete="url"
                />
                <span v-if="fieldError('website')" class="ui-error">{{ fieldError('website') }}</span>
                <span v-else class="ui-hint">Sertakan http:// atau https://.</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label">Nama PIC / Branch Manager</span>
                <input
                  v-model="form.pic_name"
                  name="pic_name"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('pic_name') }"
                  :disabled="!editable"
                  autocomplete="off"
                />
                <span v-if="fieldError('pic_name')" class="ui-error">{{ fieldError('pic_name') }}</span>
                <span v-else class="ui-hint">Tercetak di kolom tangan kanan dokumen.</span>
              </label>

              <label class="ui-field ui-col-6">
                <span class="ui-label">Nama HR Manager</span>
                <input
                  v-model="form.hr_manager_name"
                  name="hr_manager_name"
                  class="ui-control"
                  :class="{ 'is-invalid': fieldError('hr_manager_name') }"
                  :disabled="!editable"
                  autocomplete="off"
                />
                <span v-if="fieldError('hr_manager_name')" class="ui-error">
                  {{ fieldError('hr_manager_name') }}
                </span>
                <span v-else class="ui-hint">Tercetak sebagai penyetuju dari pihak HR.</span>
              </label>

              <label class="ui-field ui-col-12">
                <span class="ui-label">Alamat</span>
                <textarea
                  v-model="form.address"
                  name="address"
                  class="ui-control ui-textarea"
                  :class="{ 'is-invalid': fieldError('address') }"
                  :disabled="!editable"
                  rows="3"
                  placeholder="Jalan, nomor, kota, kode pos"
                />
                <span v-if="fieldError('address')" class="ui-error">{{ fieldError('address') }}</span>
              </label>
            </form>
          </UiCard>
        </div>

        <aside class="set-col set-col--side">
          <BranchLogoCard :branch="branch" :editable="editable" @updated="apply" />
          <BranchSignatureCard :branch="branch" :editable="editable" @updated="apply" />

          <UiCard title="Ikatan instalasi" description="Nilai yang dibaca server saat start.">
            <dl class="set-kv">
              <div>
                <dt>BRANCH_ID di .env</dt>
                <dd class="ui-mono">{{ branch.env.branch_id }}</dd>
              </div>
              <div>
                <dt>Kode di database</dt>
                <dd class="ui-mono">{{ branch.code }}</dd>
              </div>
              <div>
                <dt>Status</dt>
                <dd>
                  <UiBadge :variant="branch.env.matches ? 'success' : 'danger'" plain>
                    {{ branch.env.matches ? 'Cocok' : 'Tidak cocok' }}
                  </UiBadge>
                </dd>
              </div>
              <div>
                <dt>Zona waktu proses</dt>
                <dd class="ui-mono">{{ branch.env.timezone }}</dd>
              </div>
            </dl>
            <p class="ui-hint">
              Aplikasi ini melayani satu cabang. Kode cabang yang berbeda menandakan
              instalasi yang berbeda pula.
            </p>
          </UiCard>
        </aside>
      </div>

      <div class="set-savebar">
        <span class="ui-text-xs">
          {{ dirty ? 'Ada perubahan yang belum disimpan.' : updatedLabel }}
        </span>
        <span class="ui-pagination__spacer" />
        <UiButton variant="secondary" size="sm" :disabled="!dirty || saving" @click="revert">
          Batalkan
        </UiButton>
        <UiActionButton
          resource="branch.profile"
          action="update"
          icon="bx-save"
          label="Simpan profil"
          size="sm"
          :disabled="!dirty || saving"
          @click="save"
        />
      </div>
    </template>
  </div>
</template>
