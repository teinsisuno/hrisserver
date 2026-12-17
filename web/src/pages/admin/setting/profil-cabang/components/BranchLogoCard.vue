<script setup>
// Kartu logo cabang. Unggah dan hapus punya endpoint sendiri karena berkas
// dikirim sebagai multipart; server yang menormalkan nama & menyimpan path.
import { computed, ref } from 'vue'

import { ApiError, api } from '@/lib/api'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  branch: { type: Object, default: null },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['updated'])
const toast = useToast()

const MAX_BYTES = 2 * 1024 * 1024
const ACCEPT = 'image/png,image/jpeg,image/webp'

const input = ref(null)
const uploading = ref(false)
const removing = ref(false)
const confirmOpen = ref(false)
const error = ref('')

const logoUrl = computed(() => props.branch?.logo_url || '')
const fileName = computed(() => props.branch?.logo_path?.split('/').pop() ?? '')

function choose() {
  if (!props.editable || uploading.value) return
  error.value = ''
  input.value?.click()
}

async function onFile(event) {
  const file = event.target.files?.[0]
  // Input selalu dikosongkan supaya berkas yang sama bisa dipilih lagi
  // setelah dihapus.
  event.target.value = ''
  if (!file) return

  if (!ACCEPT.split(',').includes(file.type)) {
    error.value = 'Logo harus berupa gambar PNG, JPG, atau WebP.'
    return
  }
  if (file.size > MAX_BYTES) {
    error.value = 'Logo maksimal 2 MB.'
    return
  }

  uploading.value = true
  error.value = ''
  try {
    const body = new FormData()
    body.append('file', file)
    const data = await api.upload('/core/setting/branch/logo', body)
    emit('updated', data)
    toast.success('Logo diperbarui.')
  } catch (cause) {
    if (cause instanceof ApiError && cause.fields?.file) error.value = cause.fields.file
    else error.value = cause?.message || 'Gagal mengunggah logo.'
    toast.error(error.value)
  } finally {
    uploading.value = false
  }
}

async function remove() {
  removing.value = true
  try {
    const data = await api.delete('/core/setting/branch/logo')
    emit('updated', data)
    confirmOpen.value = false
    toast.success('Logo dihapus.')
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus logo.')
  } finally {
    removing.value = false
  }
}
</script>

<template>
  <UiCard title="Logo cabang" description="Tampil pada dokumen resmi seperti slip gaji dan kontrak.">
    <div class="set-logo">
      <img v-if="logoUrl" class="set-logo__img" :src="logoUrl" alt="Logo cabang" />
      <div v-else class="set-logo__empty">
        <UiIcon name="bx-image" />
        <span>Belum ada logo</span>
      </div>
    </div>

    <p v-if="fileName" class="set-logo__file ui-mono">{{ fileName }}</p>

    <UiAlert v-if="error" variant="danger" :title="error" />

    <input ref="input" class="set-file" type="file" :accept="ACCEPT" @change="onFile" />

    <div class="set-logo__actions">
      <UiActionButton
        resource="branch.profile"
        action="update"
        variant="secondary"
        size="sm"
        icon="bx-upload"
        :label="logoUrl ? 'Ganti logo' : 'Pilih logo'"
        :disabled="uploading || !editable"
        @click="choose"
      />
      <UiButton
        v-if="logoUrl"
        variant="ghost"
        size="sm"
        :disabled="removing || !editable"
        @click="confirmOpen = true"
      >
        <UiIcon name="bx-trash" />
        <span>Hapus</span>
      </UiButton>
    </div>

    <p class="ui-hint">PNG, JPG, atau WebP. Maksimal 2 MB. Gambar lebar (2:1) paling pas.</p>

    <UiConfirmDialog
      :open="confirmOpen"
      title="Hapus logo?"
      message="Logo akan dihapus dari cabang ini. Dokumen yang sudah tercetak tidak berubah."
      :loading="removing"
      @close="confirmOpen = false"
      @confirm="remove"
    />
  </UiCard>
</template>
