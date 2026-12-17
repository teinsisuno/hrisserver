<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { ApiError, api } from '@/lib/api'
import { formatDateShort } from '@/lib/format'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import UserFormModal from './components/UserFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const rows = ref([])
const meta = ref({ page: 1, per_page: 20, total: 0, last_page: 1 })
const loading = ref(true)
const error = ref('')

const filters = reactive({ search: '', status: '', page: 1 })

const roles = ref([])
const workBases = ref([])

const form = reactive({ open: false, user: null, saving: false, errors: {} })
const confirm = reactive({ open: false, user: null, saving: false })

const from = computed(() =>
  meta.value.total === 0 ? 0 : (meta.value.page - 1) * meta.value.per_page + 1,
)
const to = computed(() => Math.min(meta.value.page * meta.value.per_page, meta.value.total))

const columns = [
  { key: 'name', label: 'Pengguna' },
  { key: 'roles', label: 'Role' },
  { key: 'work_base', label: 'Work base' },
  { key: 'is_active', label: 'Status', align: 'center', width: 110 },
  { key: 'last_login_at', label: 'Terakhir masuk', width: 150 },
  { key: 'actions', label: '', align: 'center', width: 96 },
]

function roleLabel(row) {
  if (!row.roles.length) return 'Tanpa role'
  return row.roles.map((role) => role.name).join(', ')
}

function workBaseLabel(row) {
  if (row.work_base_scope_all) return 'Semua work base'
  if (!row.work_bases.length) return 'Belum ditugaskan'
  return row.work_bases.map((base) => base.name).join(', ')
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const query = new URLSearchParams({ page: String(filters.page), per_page: '20' })
    if (filters.search.trim()) query.set('search', filters.search.trim())
    if (filters.status) query.set('status', filters.status)
    const result = await api.page(`/core/users?${query.toString()}`)
    rows.value = result.data ?? []
    meta.value = result.meta ?? meta.value
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat daftar pengguna.'
  } finally {
    loading.value = false
  }
}

async function loadReferences() {
  try {
    const [roleList, bases] = await Promise.all([
      api.get('/core/roles'),
      api.get('/core/work-bases'),
    ])
    roles.value = roleList ?? []
    workBases.value = bases?.items ?? []
  } catch {
    // Referensi dipakai di form; kegagalan di sini tidak boleh memblokir daftar.
  }
}

let searchTimer
watch(
  () => filters.search,
  () => {
    clearTimeout(searchTimer)
    searchTimer = setTimeout(() => {
      filters.page = 1
      load()
    }, 300)
  },
)
watch(
  () => filters.status,
  () => {
    filters.page = 1
    load()
  },
)

function openCreate() {
  form.user = null
  form.errors = {}
  form.open = true
}

function openEdit(row) {
  form.user = row
  form.errors = {}
  form.open = true
}

async function save(payload) {
  form.saving = true
  form.errors = {}
  try {
    if (form.user) {
      await api.put(`/core/users/${form.user.id}`, payload)
      toast.success('Pengguna diperbarui.')
    } else {
      await api.post('/core/users', payload)
      toast.success('Pengguna ditambahkan.')
    }
    form.open = false
    await load()
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan pengguna.')
  } finally {
    form.saving = false
  }
}

function askDelete(row) {
  confirm.user = row
  confirm.open = true
}

async function doDelete() {
  if (!confirm.user) return
  confirm.saving = true
  try {
    await api.delete(`/core/users/${confirm.user.id}`)
    toast.success('Pengguna dihapus.')
    confirm.open = false
    if (rows.value.length === 1 && meta.value.page > 1) filters.page -= 1
    await load()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus pengguna.')
  } finally {
    confirm.saving = false
  }
}

function goPage(page) {
  if (page < 1 || page > meta.value.last_page) return
  filters.page = page
  load()
}

onMounted(async () => {
  await Promise.all([load(), loadReferences()])
})
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Pengguna" subtitle="Akun yang dapat masuk ke aplikasi ini dan batas datanya.">
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loading" @click="load">
          <UiIcon name="bx-refresh" />
          <span>Muat ulang</span>
        </UiButton>
        <UiActionButton
          v-if="canCreate('user')"
          resource="user"
          action="create"
          icon="bx-plus"
          label="Tambah pengguna"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat pengguna">
      <div class="iam-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="load">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <UiCard flush>
      <div class="ui-table-toolbar">
        <input
          v-model="filters.search"
          class="ui-control ui-table-search"
          type="search"
          placeholder="Cari nama atau email…"
          aria-label="Cari pengguna"
        />
        <select v-model="filters.status" class="ui-control ui-control-sm iam-select" aria-label="Status akun">
          <option value="">Semua status</option>
          <option value="active">Aktif</option>
          <option value="inactive">Nonaktif</option>
        </select>
        <span class="ui-table-toolbar__spacer" />
        <span class="ui-text-xs">{{ meta.total }} akun</span>
      </div>

      <UiDataTable :columns="columns" :rows="rows" :loading="loading" empty-text="Belum ada pengguna.">
        <template #cell:name="{ row }">
          <div class="cell-user">
            <UiAvatar :name="row.name" />
            <span>
              <span class="cell-strong">{{ row.name }}</span>
              <span class="cell-sub">{{ row.email }}</span>
            </span>
          </div>
        </template>

        <template #cell:roles="{ row }">
          <div class="iam-badges">
            <UiBadge v-for="role in row.roles" :key="role.id" :variant="role.all_permissions ? 'primary' : 'neutral'" plain>
              {{ role.name }}
            </UiBadge>
            <span v-if="!row.roles.length" class="ui-text-xs">Tanpa role</span>
          </div>
        </template>

        <template #cell:work_base="{ row }">
          <span :class="{ 'ui-text-xs': row.work_base_scope_all }">{{ workBaseLabel(row) }}</span>
        </template>

        <template #cell:is_active="{ row }">
          <UiBadge :variant="row.is_active ? 'success' : 'danger'" plain>
            {{ row.is_active ? 'Aktif' : 'Nonaktif' }}
          </UiBadge>
        </template>

        <template #cell:last_login_at="{ row }">
          <span class="ui-text-xs">{{ row.last_login_at ? formatDateShort(row.last_login_at) : 'Belum pernah' }}</span>
        </template>

        <template #cell:actions="{ row }">
          <div class="ui-row-actions">
            <UiTooltip content="Ubah pengguna">
              <UiButton
                variant="ghost"
                size="sm"
                icon-only
                :disabled="!canUpdate('user')"
                @click.stop="openEdit(row)"
              >
                <UiIcon name="bx-pencil" />
              </UiButton>
            </UiTooltip>
            <UiTooltip content="Hapus pengguna">
              <UiButton
                variant="ghost"
                size="sm"
                icon-only
                :disabled="!canDelete('user')"
                @click.stop="askDelete(row)"
              >
                <UiIcon name="bx-trash" />
              </UiButton>
            </UiTooltip>
          </div>
        </template>
      </UiDataTable>

      <div class="ui-pagination">
        <span>Menampilkan {{ from }}–{{ to }} dari {{ meta.total }}</span>
        <span class="ui-pagination__spacer" />
        <div class="ui-pagination__pages">
          <button class="ui-page-btn" :disabled="meta.page <= 1" @click="goPage(meta.page - 1)">
            <UiIcon name="bx-chevron-left" />
          </button>
          <button class="ui-page-btn" aria-current="page" disabled>{{ meta.page }}</button>
          <button
            class="ui-page-btn"
            :disabled="meta.page >= meta.last_page"
            @click="goPage(meta.page + 1)"
          >
            <UiIcon name="bx-chevron-right" />
          </button>
        </div>
      </div>
    </UiCard>

    <UserFormModal
      :open="form.open"
      :user="form.user"
      :roles="roles"
      :work-bases="workBases"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="save"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus pengguna?"
      :message="`Akun ${confirm.user?.email ?? ''} akan dihapus dan tidak dapat masuk lagi. Emailnya bisa dipakai akun baru.`"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>
