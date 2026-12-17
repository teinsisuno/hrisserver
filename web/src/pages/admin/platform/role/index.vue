<script setup>
import { computed, onMounted, reactive, ref } from 'vue'

import { ApiError, api } from '@/lib/api'
import { usePermission } from '@/composables/usePermission'
import { useToast } from '@/composables/useToast'
import PermissionMatrix from './components/PermissionMatrix.vue'
import RoleFormModal from './components/RoleFormModal.vue'

const { canCreate, canUpdate, canDelete } = usePermission()
const toast = useToast()

const roles = ref([])
const groups = ref([])
const catalogItems = ref([])
const selectedId = ref(null)
const matrix = reactive({})
const dirty = ref(false)

const loadingRoles = ref(true)
const loadingMatrix = ref(false)
const savingMatrix = ref(false)
const error = ref('')

const form = reactive({ open: false, role: null, saving: false, errors: {} })
const confirm = reactive({ open: false, saving: false })

const selected = computed(() => roles.value.find((role) => role.id === selectedId.value) ?? null)

function bitsFor(resource) {
  if (!matrix[resource]) matrix[resource] = { v: false, c: false, u: false, d: false }
  return matrix[resource]
}

async function loadRoles(preferId = null) {
  loadingRoles.value = true
  try {
    roles.value = await api.get('/core/roles')
    const target = preferId ?? selectedId.value ?? roles.value[0]?.id ?? null
    if (target && roles.value.some((role) => role.id === target)) {
      await selectRole(target)
    } else if (roles.value.length) {
      await selectRole(roles.value[0].id)
    }
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat role.'
  } finally {
    loadingRoles.value = false
  }
}

async function loadCatalog() {
  try {
    const payload = await api.get('/core/permissions')
    groups.value = payload?.groups ?? []
    catalogItems.value = payload?.items ?? []
    for (const item of catalogItems.value) bitsFor(item.resource)
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat katalog izin.'
  }
}

async function selectRole(id) {
  selectedId.value = id
  dirty.value = false
  loadingMatrix.value = true
  try {
    const payload = await api.get(`/core/roles/${id}/permissions`)
    for (const item of catalogItems.value) {
      matrix[item.resource] = { v: false, c: false, u: false, d: false }
    }
    for (const item of payload?.items ?? []) {
      if (!matrix[item.resource]) {
        matrix[item.resource] = { v: false, c: false, u: false, d: false }
      }
      matrix[item.resource] = { v: item.v, c: item.c, u: item.u, d: item.d }
    }
  } catch (cause) {
    toast.error(cause?.message || 'Gagal memuat matriks izin.')
  } finally {
    loadingMatrix.value = false
  }
}

// Aturan mengikuti backend: V adalah syarat C/U/D. Resource aksi selalu
// disimpan dengan V menyala dan hanya bit aksinya yang bermakna.
function onToggle({ resource, bit, checked, mode }) {
  const value = bitsFor(resource)
  if (mode === 'action') {
    value.v = true
    value[bit] = checked
  } else if (bit === 'v') {
    value.v = checked
    if (!checked) {
      value.c = false
      value.u = false
      value.d = false
    }
  } else {
    value[bit] = checked
    if (checked) value.v = true
  }
  dirty.value = true
}

const grantedCount = computed(() =>
  catalogItems.value.filter((item) => {
    const value = matrix[item.resource]
    if (!value) return false
    if (item.mode === 'action') {
      const key = { view: 'v', create: 'c', update: 'u', delete: 'd' }[item.action_bit] ?? 'c'
      return Boolean(value[key])
    }
    return value.v || value.c || value.u || value.d
  }).length,
)

async function saveMatrix() {
  if (!selected.value) return
  savingMatrix.value = true
  try {
    const items = []
    for (const item of catalogItems.value) {
      const value = matrix[item.resource]
      if (!value) continue
      if (item.mode === 'action') {
        const key = { view: 'v', create: 'c', update: 'u', delete: 'd' }[item.action_bit] ?? 'c'
        if (value[key]) items.push({ resource: item.resource, v: true, [key]: true })
      } else if (value.v || value.c || value.u || value.d) {
        items.push({ resource: item.resource, v: value.v, c: value.c, u: value.u, d: value.d })
      }
    }
    await api.put(`/core/roles/${selected.value.id}/permissions`, { items })
    dirty.value = false
    toast.success('Matriks izin disimpan.')
    await loadRoles(selected.value.id)
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menyimpan matriks izin.')
  } finally {
    savingMatrix.value = false
  }
}

function openCreate() {
  form.role = null
  form.errors = {}
  form.open = true
}

function openEdit() {
  form.role = selected.value
  form.errors = {}
  form.open = true
}

async function saveRole(payload) {
  form.saving = true
  form.errors = {}
  try {
    if (form.role) {
      await api.put(`/core/roles/${form.role.id}`, payload)
      toast.success('Role diperbarui.')
      form.open = false
      await loadRoles(form.role.id)
    } else {
      const created = await api.post('/core/roles', payload)
      toast.success('Role ditambahkan.')
      form.open = false
      await loadRoles(created?.id ?? null)
    }
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields && Object.keys(cause.fields).length) {
      form.errors = cause.fields
    }
    toast.error(cause?.message || 'Gagal menyimpan role.')
  } finally {
    form.saving = false
  }
}

function askDelete() {
  confirm.open = true
}

async function doDelete() {
  if (!selected.value) return
  confirm.saving = true
  try {
    await api.delete(`/core/roles/${selected.value.id}`)
    toast.success('Role dihapus.')
    confirm.open = false
    selectedId.value = null
    await loadRoles()
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus role.')
  } finally {
    confirm.saving = false
  }
}

onMounted(async () => {
  await loadCatalog()
  await loadRoles()
})
</script>

<template>
  <div class="ui-page">
    <UiPageHeader title="Role & Izin" subtitle="Atur apa yang boleh dilakukan setiap role di ruang kerjanya.">
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loadingRoles" @click="loadRoles()">
          <UiIcon name="bx-refresh" />
          <span>Muat ulang</span>
        </UiButton>
        <UiActionButton
          v-if="canCreate('role')"
          resource="role"
          action="create"
          icon="bx-plus"
          label="Tambah role"
          size="sm"
          @click="openCreate"
        />
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat data">
      <div class="iam-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="loadRoles()">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <div class="iam-split">
      <UiCard title="Role" :description="`${roles.length} role`" flush>
        <div class="iam-role-list">
          <button
            v-for="role in roles"
            :key="role.id"
            type="button"
            class="iam-role"
            :class="{ 'is-active': role.id === selectedId }"
            @click="selectRole(role.id)"
          >
            <span class="iam-role__head">
              <span class="cell-strong">{{ role.name }}</span>
              <UiBadge v-if="role.all_permissions" variant="primary" plain>Penuh</UiBadge>
              <UiBadge v-else-if="role.is_system" variant="neutral" plain>Sistem</UiBadge>
            </span>
            <span class="iam-role__meta">
              <span class="ui-mono">{{ role.code }}</span>
              <span>{{ role.engine_access.join(' + ') }}</span>
            </span>
            <span class="iam-role__meta">
              <span>{{ role.user_count }} pengguna</span>
              <span>{{ role.permission_count }} izin</span>
            </span>
          </button>
        </div>
      </UiCard>

      <UiCard
        :title="selected?.name ?? 'Matriks izin'"
        :description="selected ? `${selected.code} · ${selected.user_count} pengguna · ${grantedCount} izin dicentang` : 'Pilih role di kiri.'"
        flush
      >
        <template #actions>
          <div v-if="selected" class="ui-row-actions">
            <UiTooltip content="Ubah role">
              <UiButton variant="ghost" size="sm" icon-only :disabled="!canUpdate('role')" @click="openEdit">
                <UiIcon name="bx-pencil" />
              </UiButton>
            </UiTooltip>
            <UiTooltip content="Hapus role">
              <UiButton
                variant="ghost"
                size="sm"
                icon-only
                :disabled="!canDelete('role') || selected.is_system"
                @click="askDelete"
              >
                <UiIcon name="bx-trash" />
              </UiButton>
            </UiTooltip>
          </div>
        </template>

        <UiAlert v-if="selected?.all_permissions" variant="info" title="Role ini memakai izin penuh">
          Akses sebenarnya berasal dari wildcard, bukan dari centang di bawah. Matriks tetap bisa
          disunting untuk persiapan bila izin penuh dimatikan.
        </UiAlert>

        <div v-if="loadingMatrix" class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 70%" />
          <span class="ui-skeleton" style="width: 45%" />
        </div>
        <PermissionMatrix
          v-else-if="selected"
          :groups="groups"
          :matrix="matrix"
          :engines="selected.engine_access"
          :disabled="!canUpdate('permission')"
          @toggle="onToggle"
        />

        <div v-if="selected" class="iam-savebar">
          <span class="ui-text-xs">
            {{ dirty ? 'Ada perubahan yang belum disimpan.' : 'Semua perubahan tersimpan.' }}
          </span>
          <span class="ui-pagination__spacer" />
          <UiButton variant="secondary" size="sm" :disabled="!dirty || savingMatrix" @click="selectRole(selected.id)">
            Batalkan
          </UiButton>
          <UiActionButton
            resource="permission"
            action="update"
            icon="bx-save"
            label="Simpan matriks"
            size="sm"
            :disabled="!dirty || savingMatrix"
            @click="saveMatrix"
          />
        </div>
      </UiCard>
    </div>

    <RoleFormModal
      :open="form.open"
      :role="form.role"
      :saving="form.saving"
      :errors="form.errors"
      @close="form.open = false"
      @submit="saveRole"
    />

    <UiConfirmDialog
      :open="confirm.open"
      title="Hapus role?"
      :message="`Role ${selected?.name ?? ''} akan dihapus. Role yang masih dipakai pengguna atau role sistem akan ditolak server.`"
      :loading="confirm.saving"
      @close="confirm.open = false"
      @confirm="doDelete"
    />
  </div>
</template>
