<script setup>
// Tanda tangan PIC: bisa digambar langsung (mouse/jari/stylus) atau diunggah
// sebagai gambar. Server menyimpannya sebagai PNG/JPG/WebP di storage.
import { computed, nextTick, ref, watch } from 'vue'

import { ApiError, api } from '@/lib/api'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  branch: { type: Object, default: null },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['updated'])
const toast = useToast()

const MAX_BYTES = 1024 * 1024
const ACCEPT = 'image/png,image/jpeg,image/webp'
const INK = '#111827'

const padOpen = ref(false)
const canvas = ref(null)
const input = ref(null)
const hasInk = ref(false)
const saving = ref(false)
const uploading = ref(false)
const removing = ref(false)
const confirmOpen = ref(false)
const error = ref('')

let drawing = false

const signatureUrl = computed(() => props.branch?.pic_signature_url || '')
const picName = computed(() => props.branch?.pic_name || '')

/* ------------------------------------------------------------ gambar --- */

function prepare() {
  const element = canvas.value
  if (!element) return
  const rect = element.getBoundingClientRect()
  const ratio = window.devicePixelRatio || 1
  element.width = Math.max(1, Math.round(rect.width * ratio))
  element.height = Math.max(1, Math.round(rect.height * ratio))

  const context = element.getContext('2d')
  context.setTransform(1, 0, 0, 1, 0, 0)
  context.scale(ratio, ratio)
  context.lineWidth = 2.2
  context.lineCap = 'round'
  context.lineJoin = 'round'
  context.strokeStyle = INK
  context.fillStyle = INK
}

function locate(event) {
  const rect = canvas.value.getBoundingClientRect()
  return { x: event.clientX - rect.left, y: event.clientY - rect.top }
}

function onDown(event) {
  if (!props.editable || !canvas.value) return
  event.preventDefault()
  drawing = true
  // Penangkapan pointer bisa ditolak (pointer sintetis di uji otomatis atau
  // pointer yang sudah lepas); menggambar tetap boleh berjalan tanpa itu.
  try {
    canvas.value.setPointerCapture?.(event.pointerId)
  } catch {
    /* abaikan */
  }

  const context = canvas.value.getContext('2d')
  const { x, y } = locate(event)
  // Satu klik tetap meninggalkan titik, bukan goresan kosong.
  context.beginPath()
  context.arc(x, y, 1.1, 0, Math.PI * 2)
  context.fill()
  context.beginPath()
  context.moveTo(x, y)
  hasInk.value = true
}

function onMove(event) {
  if (!drawing || !canvas.value) return
  event.preventDefault()
  const context = canvas.value.getContext('2d')
  const { x, y } = locate(event)
  context.lineTo(x, y)
  context.stroke()
}

function onUp(event) {
  if (!drawing) return
  drawing = false
  if (event?.pointerId != null) {
    try {
      canvas.value?.releasePointerCapture?.(event.pointerId)
    } catch {
      /* pointer sudah tidak ditangkap */
    }
  }
}

function clearPad() {
  const element = canvas.value
  if (!element) return
  const context = element.getContext('2d')
  context.clearRect(0, 0, element.width, element.height)
  hasInk.value = false
}

function openPad() {
  if (!props.editable) return
  error.value = ''
  hasInk.value = false
  padOpen.value = true
  // Ukuran kanvas baru bisa diukur setelah modal tampil.
  nextTick(prepare)
}

watch(padOpen, (open) => {
  if (!open) drawing = false
})

/* -------------------------------------------------------------- unggah -- */

function choose() {
  if (!props.editable || uploading.value) return
  error.value = ''
  input.value?.click()
}

async function send(blob, filename) {
  const body = new FormData()
  body.append('file', new File([blob], filename, { type: blob.type || 'image/png' }))
  const data = await api.upload('/core/setting/branch/signature', body)
  emit('updated', data)
}

function message(cause, fallback) {
  if (cause instanceof ApiError && cause.fields?.file) return cause.fields.file
  return cause?.message || fallback
}

async function savePad() {
  if (!hasInk.value || saving.value) return
  saving.value = true
  error.value = ''
  try {
    const blob = await new Promise((resolve) => canvas.value.toBlob(resolve, 'image/png'))
    if (!blob) throw new Error('Goresan tanda tangan tidak dapat dibaca.')
    await send(blob, 'tanda-tangan.png')
    padOpen.value = false
    toast.success('Tanda tangan disimpan.')
  } catch (cause) {
    error.value = message(cause, 'Gagal menyimpan tanda tangan.')
    toast.error(error.value)
  } finally {
    saving.value = false
  }
}

async function onFile(event) {
  const file = event.target.files?.[0]
  // Dikosongkan supaya berkas yang sama bisa dipilih lagi setelah dihapus.
  event.target.value = ''
  if (!file) return
  if (!ACCEPT.split(',').includes(file.type)) {
    error.value = 'Tanda tangan harus berupa gambar PNG, JPG, atau WebP.'
    return
  }
  if (file.size > MAX_BYTES) {
    error.value = 'Tanda tangan maksimal 1 MB.'
    return
  }

  uploading.value = true
  error.value = ''
  try {
    await send(file, file.name || 'tanda-tangan.png')
    toast.success('Tanda tangan disimpan.')
  } catch (cause) {
    error.value = message(cause, 'Gagal mengunggah tanda tangan.')
    toast.error(error.value)
  } finally {
    uploading.value = false
  }
}

async function remove() {
  removing.value = true
  try {
    const data = await api.delete('/core/setting/branch/signature')
    emit('updated', data)
    confirmOpen.value = false
    toast.success('Tanda tangan dihapus.')
  } catch (cause) {
    toast.error(cause?.message || 'Gagal menghapus tanda tangan.')
  } finally {
    removing.value = false
  }
}
</script>

<template>
  <UiCard
    title="Tanda tangan PIC"
    description="Dipakai pada dokumen yang ditandatangani Branch Manager."
  >
    <div class="set-sign">
      <img v-if="signatureUrl" class="set-sign__img" :src="signatureUrl" alt="Tanda tangan PIC" />
      <div v-else class="set-sign__empty">
        <UiIcon name="bx-pen" />
        <span>Belum ada tanda tangan</span>
      </div>
    </div>

    <p v-if="picName" class="set-sign__caption">
      Penanda tangan: <strong>{{ picName }}</strong>
    </p>
    <p v-else class="set-sign__caption">
      Isi "Nama PIC / Branch Manager" agar dokumen punya penanda tangan.
    </p>

    <UiAlert v-if="error" variant="danger">{{ error }}</UiAlert>

    <input ref="input" class="set-file" type="file" :accept="ACCEPT" @change="onFile" />

    <div class="set-sign__actions">
      <UiActionButton
        resource="branch.profile"
        action="update"
        variant="secondary"
        size="sm"
        icon="bx-pen"
        label="Gambar tanda tangan"
        :disabled="!editable || saving"
        @click="openPad"
      />
      <UiActionButton
        resource="branch.profile"
        action="update"
        variant="secondary"
        size="sm"
        icon="bx-upload"
        label="Unggah"
        :disabled="!editable || uploading"
        @click="choose"
      />
      <UiButton
        v-if="signatureUrl"
        variant="ghost"
        size="sm"
        :disabled="!editable || removing"
        @click="confirmOpen = true"
      >
        <UiIcon name="bx-trash" />
        <span>Hapus</span>
      </UiButton>
    </div>

    <p class="ui-hint">
      Gambar langsung dengan mouse, jari, atau stylus — atau unggah PNG/JPG/WebP maksimal 1 MB.
    </p>

    <UiModal
      :open="padOpen"
      title="Gambar tanda tangan"
      description="Goresan disimpan sebagai gambar PNG dan dipakai pada dokumen."
      size="lg"
      :closeable="!saving"
      @close="padOpen = false"
    >
      <canvas
        ref="canvas"
        class="set-sign__canvas"
        aria-label="Area gambar tanda tangan"
        @pointerdown="onDown"
        @pointermove="onMove"
        @pointerup="onUp"
        @pointerleave="onUp"
        @pointercancel="onUp"
      />
      <p class="ui-hint set-sign__pad-tip">
        Tekan lalu geser untuk menggambar. Tombol "Hapus goresan" mengulang dari awal.
      </p>

      <template #footer>
        <UiButton variant="secondary" :disabled="saving" @click="padOpen = false">Batal</UiButton>
        <UiButton variant="secondary" :disabled="!hasInk || saving" @click="clearPad">
          <UiIcon name="bx-eraser" />
          <span>Hapus goresan</span>
        </UiButton>
        <UiButton :loading="saving" :disabled="!hasInk || saving" @click="savePad">
          Simpan tanda tangan
        </UiButton>
      </template>
    </UiModal>

    <UiConfirmDialog
      :open="confirmOpen"
      title="Hapus tanda tangan?"
      message="Tanda tangan PIC akan dihapus. Dokumen yang sudah tercetak tidak berubah."
      :loading="removing"
      @close="confirmOpen = false"
      @confirm="remove"
    />
  </UiCard>
</template>
