<script setup>
// Field identitas & profil karyawan. Dipakai wizard tambah dan halaman ubah,
// supaya daftar field tidak ditulis dua kali.
import { computed } from 'vue'

const props = defineProps({
  form: { type: Object, required: true },
  options: { type: Object, default: () => ({ references: {} }) },
  errors: { type: Object, default: () => ({}) },
  mode: { type: String, default: 'create' },
})

const references = computed(() => props.options.references ?? {})

const refOptions = (group) =>
  (references.value[group] ?? []).map((item) => ({ value: item.code, label: item.label }))

const error = (field) => props.errors[field] ?? ''
</script>

<template>
  <div class="ui-form-grid">
    <UiField class="ui-col-4" label="Kode karyawan" :error="error('employee_code')" :hint="mode === 'create' ? 'Kosongkan untuk dibuat otomatis (EMP260001).' : 'Kode tidak dapat diubah.'">
      <input v-model="form.employee.employee_code" class="ui-control" :disabled="mode === 'edit'" :class="{ 'is-invalid': error('employee_code') }" />
    </UiField>
    <UiField class="ui-col-4" label="NIP" :error="error('nip')">
      <input v-model="form.employee.nip" class="ui-control" :class="{ 'is-invalid': error('nip') }" />
    </UiField>
    <UiField class="ui-col-4" label="NIK" :error="error('nik')" hint="16 digit angka.">
      <input v-model="form.employee.nik" inputmode="numeric" maxlength="16" class="ui-control" :class="{ 'is-invalid': error('nik') }" />
    </UiField>

    <UiField class="ui-col-8" label="Nama lengkap" required :error="error('name')">
      <input v-model="form.employee.name" class="ui-control" :class="{ 'is-invalid': error('name') }" />
    </UiField>
    <UiField class="ui-col-4" label="Jenis kelamin" :error="error('gender')">
      <UiSelect v-model="form.profile.gender" :options="refOptions('gender')" placeholder="Pilih" />
    </UiField>

    <UiField class="ui-col-4" label="Tempat lahir" :error="error('place_of_birth')">
      <input v-model="form.profile.place_of_birth" class="ui-control" />
    </UiField>
    <UiField class="ui-col-4" label="Tanggal lahir" :error="error('date_of_birth')">
      <input v-model="form.profile.date_of_birth" type="date" class="ui-control" :class="{ 'is-invalid': error('date_of_birth') }" />
    </UiField>
    <UiField class="ui-col-4" label="Agama" :error="error('religion')">
      <UiSelect v-model="form.profile.religion" :options="refOptions('religion')" placeholder="Pilih" />
    </UiField>

    <UiField class="ui-col-4" label="Status perkawinan" :error="error('marital_status')">
      <UiSelect v-model="form.profile.marital_status" :options="refOptions('marital_status')" placeholder="Pilih" />
    </UiField>
    <UiField class="ui-col-4" label="Golongan darah" :error="error('blood_type')">
      <UiSelect v-model="form.profile.blood_type" :options="refOptions('blood_type')" placeholder="Pilih" />
    </UiField>
    <UiField class="ui-col-4" label="Status PTKP" :error="error('ptkp')">
      <UiSelect v-model="form.profile.ptkp" :options="refOptions('ptkp')" placeholder="Pilih" />
    </UiField>

    <UiField class="ui-col-4" label="Telepon" :error="error('phone')">
      <input v-model="form.profile.phone" class="ui-control" />
    </UiField>
    <UiField class="ui-col-4" label="Email" :error="error('email')">
      <input v-model="form.profile.email" type="email" class="ui-control" :class="{ 'is-invalid': error('email') }" />
    </UiField>
    <UiField class="ui-col-4" label="Kode pos" :error="error('postal_code')">
      <input v-model="form.profile.postal_code" class="ui-control" />
    </UiField>

    <UiField class="ui-col-12" label="Alamat" :error="error('address')">
      <textarea v-model="form.profile.address" rows="2" class="ui-control ui-textarea" />
    </UiField>

    <div class="ui-col-12">
      <div class="dom-section-title">Pajak & BPJS</div>
    </div>
    <UiField class="ui-col-4" label="NPWP" :error="error('npwp')">
      <input v-model="form.profile.npwp" class="ui-control" />
    </UiField>
    <UiField class="ui-col-4" label="BPJS Ketenagakerjaan" :error="error('bpjs_ketenagakerjaan')">
      <input v-model="form.profile.bpjs_ketenagakerjaan" class="ui-control" />
    </UiField>
    <UiField class="ui-col-4" label="BPJS Kesehatan" :error="error('bpjs_kesehatan')">
      <input v-model="form.profile.bpjs_kesehatan" class="ui-control" />
    </UiField>

    <div class="ui-col-12">
      <div class="dom-section-title">Rekening bank</div>
    </div>
    <UiField class="ui-col-3" label="Bank" :error="error('bank_name')">
      <UiSelect v-model="form.profile.bank_name" :options="refOptions('bank')" placeholder="Pilih" />
    </UiField>
    <UiField class="ui-col-3" label="Nomor rekening" :error="error('bank_account_number')">
      <input v-model="form.profile.bank_account_number" class="ui-control" />
    </UiField>
    <UiField class="ui-col-3" label="Nama pemilik" :error="error('bank_account_name')">
      <input v-model="form.profile.bank_account_name" class="ui-control" />
    </UiField>
    <UiField class="ui-col-3" label="Cabang" :error="error('bank_cabang')">
      <input v-model="form.profile.bank_cabang" class="ui-control" />
    </UiField>
  </div>
</template>
