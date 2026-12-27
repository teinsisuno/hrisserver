<script setup>
import { computed, ref, watch } from 'vue'

import { api } from '@/lib/api'
import { formatNumber } from '@/lib/format'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  employee: { type: Object, default: null },
  terminationType: { type: String, default: '' },
  options: { type: Object, default: () => ({ references: {} }) },
})

const emit = defineEmits(['close', 'success'])
const toast = useToast()

const submitting = ref(false)
const errors = ref({})
const form = ref(emptyForm())

function localDate(offsetDays = 0) {
  const date = new Date()
  date.setDate(date.getDate() + offsetDays)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function emptyForm() {
  return {
    termination_date: localDate(0),
    effective_date: localDate(1),
    reason: '',
    settlement_amount: null,
    settlement_notes: '',
    clearance_asset: false,
    clearance_finance: false,
    clearance_it: false,
    clearance_notes: '',
    is_eligible_for_rehire: false,
  }
}

const typeLabel = computed(() => {
  const entries = props.options?.references?.termination_type ?? []
  return entries.find((item) => item.code === props.terminationType)?.label ?? props.terminationType
})
const title = computed(() => (typeLabel.value ? `Pengakhiran: ${typeLabel.value}` : 'Pengakhiran Kerja'))

const settlementDisplay = computed(() =>
  form.value.settlement_amount === null ? '' : formatNumber(form.value.settlement_amount),
)

function onSettlementInput(event) {
  const digits = String(event.target.value).replace(/\D/g, '')
  form.value.settlement_amount = digits ? Number(digits) : null
}

watch(() => form.value.termination_date, (value) => {
  if (value && form.value.effective_date && form.value.effective_date < value) {
    form.value.effective_date = value
  }
})

watch(() => props.open, (open) => {
  if (!open) return
  form.value = emptyForm()
  errors.value = {}
})

async function submit() {
  errors.value = {}
  if (!form.value.reason.trim()) {
    errors.value = { reason: 'Alasan pengakhiran harus diisi.' }
    return
  }
  if (!form.value.effective_date) {
    errors.value = { effective_date: 'Tanggal efektif wajib diisi.' }
    return
  }
  if (form.value.effective_date < form.value.termination_date) {
    errors.value = { effective_date: 'Tanggal efektif tidak boleh mendahului tanggal keputusan.' }
    return
  }
  submitting.value = true
  try {
    const created = await api.post(`/core/employees/${props.employee.id}/terminations`, {
      termination_type: props.terminationType,
      termination_date: form.value.termination_date,
      effective_date: form.value.effective_date,
      reason: form.value.reason.trim(),
      settlement_amount: form.value.settlement_amount,
      settlement_notes: form.value.settlement_notes.trim() || null,
      clearance_asset: form.value.clearance_asset,
      clearance_finance: form.value.clearance_finance,
      clearance_it: form.value.clearance_it,
      clearance_notes: form.value.clearance_notes.trim() || null,
      is_eligible_for_rehire: form.value.is_eligible_for_rehire,
    })
    toast.success('Pengakhiran karyawan berhasil dicatat.')
    emit('success', created)
  } catch (cause) {
    if (cause?.fields && Object.keys(cause.fields).length) {
      errors.value = cause.fields
    } else {
      toast.error(cause?.message || 'Gagal menyimpan pengakhiran.')
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <UiModal
    :open="open"
    :title="title"
    size="lg"
    :closeable="!submitting"
    @close="emit('close')"
  >
    <div v-if="employee" class="dom-form-stack">
      <UiAlert variant="warning" title="Perhatian">
        <strong>{{ employee.name }}</strong><span v-if="employee.employee_code"> · {{ employee.employee_code }}</span>.
        Periode kerjanya ditutup pada tanggal efektif dan statusnya menjadi nonaktif. Riwayat kerja, kontrak, dan dokumennya tetap tersimpan.
      </UiAlert>

      <div class="ui-form-grid">
        <UiField class="ui-col-6" label="Tanggal Keputusan" required :error="errors.termination_date">
          <input v-model="form.termination_date" type="date" class="ui-control" />
        </UiField>
        <UiField class="ui-col-6" label="Tanggal Efektif (hari kerja terakhir)" required :error="errors.effective_date">
          <input v-model="form.effective_date" type="date" class="ui-control" :min="form.termination_date" />
        </UiField>
        <UiField class="ui-col-12" label="Alasan" required :error="errors.reason">
          <textarea v-model="form.reason" rows="3" class="ui-control ui-textarea" placeholder="Jelaskan alasan pengakhiran…" />
        </UiField>
      </div>

      <div class="ui-card ui-card-flush dom-form-section">
        <h3 class="dom-form-section-title">Uang Pisah / Settlement</h3>
        <div class="ui-form-grid">
          <UiField class="ui-col-6" label="Jumlah" :error="errors.settlement_amount">
            <div class="dom-money-input">
              <span>Rp</span>
              <input
                :value="settlementDisplay"
                type="text"
                inputmode="numeric"
                class="ui-control"
                placeholder="0"
                @input="onSettlementInput"
              />
            </div>
          </UiField>
          <UiField class="ui-col-6" label="Keterangan" :error="errors.settlement_notes">
            <textarea v-model="form.settlement_notes" rows="2" class="ui-control ui-textarea" placeholder="Dasar perhitungan uang pisah (opsional)" />
          </UiField>
        </div>
      </div>

      <div class="ui-card ui-card-flush dom-form-section">
        <h3 class="dom-form-section-title">Exit Clearance</h3>
        <div class="dom-form-stack">
          <label class="dom-switch">
            <input v-model="form.clearance_asset" type="checkbox" class="ui-switch" />
            <span class="dom-switch__title">Pengembalian aset perusahaan (laptop, ID card, dll)</span>
          </label>
          <label class="dom-switch">
            <input v-model="form.clearance_finance" type="checkbox" class="ui-switch" />
            <span class="dom-switch__title">Keuangan bersih (kasbon, pinjaman)</span>
          </label>
          <label class="dom-switch">
            <input v-model="form.clearance_it" type="checkbox" class="ui-switch" />
            <span class="dom-switch__title">Akun IT dinonaktifkan (email, akses sistem)</span>
          </label>
          <UiField label="Catatan Clearance" :error="errors.clearance_notes">
            <textarea v-model="form.clearance_notes" rows="2" class="ui-control ui-textarea" placeholder="Catatan tambahan (opsional)" />
          </UiField>
        </div>
      </div>

      <label class="dom-switch">
        <input v-model="form.is_eligible_for_rehire" type="checkbox" class="ui-switch" />
        <span class="dom-switch__title">Boleh dipekerjakan kembali di masa depan</span>
      </label>

      <p v-if="errors.employee" class="ui-error">{{ errors.employee }}</p>
      <p v-if="errors.termination_type" class="ui-error">{{ errors.termination_type }}</p>
    </div>

    <template #footer>
      <UiButton variant="secondary" :disabled="submitting" @click="emit('close')">Batal</UiButton>
      <UiButton variant="danger" :loading="submitting" @click="submit">Catat Pengakhiran</UiButton>
    </template>
  </UiModal>
</template>
