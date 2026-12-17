<script setup>
// Form pengguna (tambah/ubah). Validasi akhir tetap di server; di sini hanya
// pemeriksaan supaya kesalahan sepele tidak perlu perjalanan ke server.
import { computed, reactive, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  user: { type: Object, default: null },
  roles: { type: Array, default: () => [] },
  workBases: { type: Array, default: () => [] },
  saving: { type: Boolean, default: false },
  errors: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['close', 'submit'])

const isEdit = computed(() => Boolean(props.user))
const title = computed(() => (isEdit.value ? 'Ubah pengguna' : 'Tambah pengguna'))

const form = reactive({
  name: '',
  email: '',
  password: '',
  phone: '',
  is_active: true,
  must_change_password: false,
  work_base_scope_all: false,
  role_ids: [],
  work_base_ids: [],
})

const local = reactive({})

function reset() {
  const user = props.user
  form.name = user?.name ?? ''
  form.email = user?.email ?? ''
  form.password = ''
  form.phone = user?.phone ?? ''
  form.is_active = user?.is_active ?? true
  form.must_change_password = user?.must_change_password ?? false
  form.work_base_scope_all = user?.work_base_scope_all ?? false
  form.role_ids = [...(user?.role_ids ?? [])]
  form.work_base_ids = [...(user?.work_base_ids ?? [])]
  Object.keys(local).forEach((key) => delete local[key])
}

watch(
  () => [props.open, props.user],
  () => {
    if (props.open) reset()
  },
  { immediate: true },
)

function toggle(list, id) {
  const index = list.indexOf(id)
  if (index >= 0) list.splice(index, 1)
  else list.push(id)
}

// "Semua work base" berarti penugasan per work base tidak relevan.
function onScopeAll(event) {
  form.work_base_scope_all = event.target.checked
  if (form.work_base_scope_all) form.work_base_ids = []
}

function submit() {
  Object.keys(local).forEach((key) => delete local[key])
  if (!form.name.trim()) local.name = 'Nama wajib diisi.'
  if (!form.email.trim()) local.email = 'Email wajib diisi.'
  if (!isEdit.value && form.password.length < 8) {
    local.password = 'Kata sandi minimal 8 karakter.'
  }
  if (isEdit.value && form.password && form.password.length < 8) {
    local.password = 'Kata sandi minimal 8 karakter.'
  }
  if (!form.work_base_scope_all && form.work_base_ids.length === 0) {
    local.work_base_ids = 'Pilih minimal satu work base, atau centang "semua work base".'
  }
  if (Object.keys(local).length > 0) return

  const payload = {
    name: form.name.trim(),
    email: form.email.trim(),
    phone: form.phone.trim() || null,
    is_active: form.is_active,
    must_change_password: form.must_change_password,
    work_base_scope_all: form.work_base_scope_all,
    role_ids: [...form.role_ids],
    work_base_ids: form.work_base_scope_all ? [] : [...form.work_base_ids],
  }
  if (form.password) payload.password = form.password
  emit('submit', payload)
}

const fieldError = (name) => local[name] || props.errors[name] || ''
</script>

<template>
  <UiModal :open="open" :title="title" size="lg" :closeable="!saving" @close="emit('close')">
    <form class="iam-form" @submit.prevent="submit">
      <div class="ui-form-section">
        <div class="ui-form-section__title">Identitas</div>
        <div class="ui-form-grid">
          <label class="ui-field ui-col-6">
            <span class="ui-label ui-label-required">Nama</span>
            <input v-model="form.name" class="ui-control" :class="{ 'is-invalid': fieldError('name') }" autocomplete="off" />
            <span v-if="fieldError('name')" class="ui-error">{{ fieldError('name') }}</span>
          </label>

          <label class="ui-field ui-col-6">
            <span class="ui-label ui-label-required">Email</span>
            <input
              v-model="form.email"
              type="email"
              class="ui-control"
              :class="{ 'is-invalid': fieldError('email') }"
              autocomplete="off"
            />
            <span v-if="fieldError('email')" class="ui-error">{{ fieldError('email') }}</span>
          </label>

          <label class="ui-field ui-col-6">
            <span class="ui-label">Nomor telepon</span>
            <input v-model="form.phone" class="ui-control" autocomplete="off" />
            <span v-if="fieldError('phone')" class="ui-error">{{ fieldError('phone') }}</span>
          </label>

          <label class="ui-field ui-col-6">
            <span class="ui-label" :class="{ 'ui-label-required': !isEdit }">Kata sandi</span>
            <input
              v-model="form.password"
              type="password"
              class="ui-control"
              :class="{ 'is-invalid': fieldError('password') }"
              autocomplete="new-password"
              :placeholder="isEdit ? 'Kosongkan bila tidak diganti' : 'Minimal 8 karakter'"
            />
            <span v-if="fieldError('password')" class="ui-error">{{ fieldError('password') }}</span>
            <span v-else-if="isEdit" class="ui-hint">Diisi hanya bila kata sandi ingin diganti.</span>
          </label>
        </div>
      </div>

      <div class="ui-form-section">
        <div class="ui-form-section__title">Akses</div>

        <label class="ui-field ui-col-6">
          <span class="ui-label">Role</span>
          <div class="iam-checks">
            <label v-for="role in roles" :key="role.id" class="iam-check">
              <input
                type="checkbox"
                class="ui-checkbox"
                :checked="form.role_ids.includes(role.id)"
                @change="toggle(form.role_ids, role.id)"
              />
              <span class="iam-check__body">
                <span class="iam-check__title">{{ role.name }}</span>
                <span class="iam-check__meta">
                  {{ role.engine_access.join(' + ') }} ·
                  {{ role.all_permissions ? 'izin penuh' : `${role.permission_count} izin` }}
                </span>
              </span>
            </label>
          </div>
          <span v-if="fieldError('role_ids')" class="ui-error">{{ fieldError('role_ids') }}</span>
          <span v-else class="ui-hint">
            Tanpa role, akun bisa dibuat tetapi tidak dapat masuk ke ruang kerja mana pun.
          </span>
        </label>

        <label class="iam-switch-row">
          <input
            type="checkbox"
            class="ui-switch"
            :checked="form.work_base_scope_all"
            @change="onScopeAll"
          />
          <span>
            <span class="iam-check__title">Semua work base</span>
            <span class="iam-check__meta">
              Bila dimatikan, akun hanya melihat work base yang dipilih di bawah.
            </span>
          </span>
        </label>

        <div v-if="!form.work_base_scope_all" class="iam-checks">
          <label v-for="base in workBases" :key="base.id" class="iam-check">
            <input
              type="checkbox"
              class="ui-checkbox"
              :checked="form.work_base_ids.includes(base.id)"
              @change="toggle(form.work_base_ids, base.id)"
            />
            <span class="iam-check__body">
              <span class="iam-check__title">{{ base.name }}</span>
              <span class="iam-check__meta">{{ base.code }}</span>
            </span>
          </label>
        </div>
        <span v-if="fieldError('work_base_ids')" class="ui-error">{{ fieldError('work_base_ids') }}</span>
      </div>

      <div class="ui-form-section">
        <div class="ui-form-section__title">Status</div>
        <div class="iam-toggle-list">
          <label class="iam-switch-row">
            <input v-model="form.is_active" type="checkbox" class="ui-switch" />
            <span>
              <span class="iam-check__title">Akun aktif</span>
              <span class="iam-check__meta">Akun nonaktif tidak bisa masuk.</span>
            </span>
          </label>
          <label class="iam-switch-row">
            <input v-model="form.must_change_password" type="checkbox" class="ui-switch" />
            <span>
              <span class="iam-check__title">Wajib ganti kata sandi</span>
              <span class="iam-check__meta">Penanda untuk alur paksa ganti sandi (menyusul).</span>
            </span>
          </label>
        </div>
        <span v-if="fieldError('is_active')" class="ui-error">{{ fieldError('is_active') }}</span>
      </div>
    </form>

    <template #footer>
      <UiButton variant="secondary" :disabled="saving" @click="emit('close')">Batal</UiButton>
      <UiButton :loading="saving" @click="submit">
        {{ isEdit ? 'Simpan perubahan' : 'Simpan pengguna' }}
      </UiButton>
    </template>
  </UiModal>
</template>

