<script setup>
// Identitas instalasi: jawaban atas "instalasi ini cabang apa, versi apa,
// database dan folder mana". Semua nilai berasal dari server, tidak diisi
// manual — halaman ini bersifat baca saja.
import { computed, onMounted, ref } from 'vue'

import { api } from '@/lib/api'

const loading = ref(true)
const error = ref('')
const data = ref(null)

const instance = computed(() => data.value?.instance ?? {})
const app = computed(() => data.value?.app ?? {})
const database = computed(() => data.value?.database ?? {})
const storage = computed(() => data.value?.storage ?? {})
const web = computed(() => data.value?.web ?? {})

function formatUptime(seconds) {
  const total = Math.max(0, Math.floor(Number(seconds) || 0))
  const days = Math.floor(total / 86400)
  const hours = Math.floor((total % 86400) / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  if (days > 0) return `${days} hari ${hours} jam`
  if (hours > 0) return `${hours} jam ${minutes} menit`
  if (minutes > 0) return `${minutes} menit`
  return `${total} detik`
}

function formatBytes(bytes) {
  const value = Math.abs(Number(bytes) || 0)
  if (value < 1024) return `${value} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let size = value / 1024
  let index = 0
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024
    index += 1
  }
  return `${size.toFixed(size >= 10 ? 0 : 1)} ${units[index]}`
}

function formatNumber(value) {
  return new Intl.NumberFormat('id-ID').format(Number(value) || 0)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api.get('/core/setting/instance')
  } catch (cause) {
    error.value = cause?.message || 'Gagal memuat identitas instalasi.'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="ui-page">
    <UiPageHeader
      title="Identitas Instalasi"
      subtitle="Pembeda instalasi satu dengan lainnya: cabang, versi, database, dan folder."
    >
      <template #actions>
        <UiButton variant="secondary" size="sm" :loading="loading" @click="load">
          <UiIcon name="bx-refresh" />
          <span>Muat ulang</span>
        </UiButton>
      </template>
    </UiPageHeader>

    <UiAlert v-if="error" variant="danger" title="Gagal memuat data">
      <div class="iam-inline">
        <span>{{ error }}</span>
        <UiButton variant="secondary" size="sm" @click="load">Coba lagi</UiButton>
      </div>
    </UiAlert>

    <div v-if="loading" class="set-grid">
      <div v-for="index in 4" :key="index" class="ui-card">
        <div class="ui-empty" style="padding: 32px 16px">
          <span class="ui-skeleton" style="width: 70%" />
          <span class="ui-skeleton" style="width: 50%" />
        </div>
      </div>
    </div>

    <template v-else-if="data">
      <UiAlert
        v-if="!instance.branch_match"
        variant="warning"
        title="Kode cabang tidak cocok dengan .env"
      >
        Tabel branch berisi <strong>{{ instance.branch_code ?? '—' }}</strong>, sedangkan
        BRANCH_ID berisi <strong>{{ instance.branch_id_env }}</strong>. Server seharusnya menolak
        start pada keadaan ini; periksa .env.
      </UiAlert>

      <div class="set-grid">
        <UiCard title="Instalasi" description="Identitas yang membedakan instalasi ini.">
          <dl class="set-kv">
            <div>
              <dt>Kunci instalasi</dt>
              <dd class="ui-mono set-kv__wrap">{{ instance.key }}</dd>
            </div>
            <div>
              <dt>Kode cabang</dt>
              <dd class="ui-mono">{{ instance.branch_code ?? '—' }}</dd>
            </div>
            <div>
              <dt>Nama perusahaan</dt>
              <dd>{{ instance.company_name ?? '—' }}</dd>
            </div>
            <div>
              <dt>Nama cabang</dt>
              <dd>{{ instance.branch_name ?? '—' }}</dd>
            </div>
            <div>
              <dt>Zona waktu cabang</dt>
              <dd class="ui-mono">{{ instance.branch_timezone ?? '—' }}</dd>
            </div>
            <div>
              <dt>BRANCH_ID di .env</dt>
              <dd class="ui-mono">{{ instance.branch_id_env }}</dd>
            </div>
            <div>
              <dt>Kecocokan</dt>
              <dd>
                <UiBadge :variant="instance.branch_match ? 'success' : 'danger'" plain>
                  {{ instance.branch_match ? 'Cocok' : 'Tidak cocok' }}
                </UiBadge>
              </dd>
            </div>
          </dl>
        </UiCard>

        <UiCard title="Aplikasi" description="Proses yang sedang melayani permintaan.">
          <dl class="set-kv">
            <div>
              <dt>Versi</dt>
              <dd class="ui-mono">
                {{ app.version }}
                <UiBadge v-if="app.modified" variant="warning" plain>berubah lokal</UiBadge>
              </dd>
            </div>
            <div>
              <dt>Revisi</dt>
              <dd class="ui-mono set-kv__wrap">{{ app.revision || 'tidak tercatat' }}</dd>
            </div>
            <div>
              <dt>Go &amp; platform</dt>
              <dd class="ui-mono">{{ app.go_version }} · {{ app.platform }}</dd>
            </div>
            <div>
              <dt>Lingkungan</dt>
              <dd>
                <UiBadge variant="neutral" plain>{{ app.env }}</UiBadge>
                <span class="ui-mono"> port {{ app.port }}</span>
              </dd>
            </div>
            <div>
              <dt>Mulai</dt>
              <dd class="ui-mono">{{ app.started_at }}</dd>
            </div>
            <div>
              <dt>Sudah berjalan</dt>
              <dd>{{ formatUptime(app.uptime_seconds) }}</dd>
            </div>
            <div>
              <dt>Waktu server</dt>
              <dd class="ui-mono">{{ app.server_time }}</dd>
            </div>
            <div>
              <dt>Umur sesi</dt>
              <dd>{{ app.session_ttl_hours }} jam</dd>
            </div>
          </dl>
        </UiCard>

        <UiCard title="Database" description="Skema yang dipakai kedua engine.">
          <dl class="set-kv">
            <div>
              <dt>Nama database</dt>
              <dd class="ui-mono">{{ database.name || '—' }}</dd>
            </div>
            <div>
              <dt>Server</dt>
              <dd class="ui-mono">{{ database.server || '—' }}</dd>
            </div>
            <div>
              <dt>Tabel</dt>
              <dd>{{ formatNumber(database.tables) }}</dd>
            </div>
            <div>
              <dt>Migrasi terpasang</dt>
              <dd>{{ formatNumber(database.migrations) }}</dd>
            </div>
            <div>
              <dt>Migrasi terakhir</dt>
              <dd class="ui-mono set-kv__wrap">
                {{ database.latest_migration?.version ?? '—' }}
                <span v-if="database.latest_migration?.applied_at" class="cell-sub">
                  {{ database.latest_migration.applied_at }}
                </span>
              </dd>
            </div>
          </dl>

          <div class="set-subtitle">Riwayat migrasi terakhir</div>
          <ul class="set-migrations">
            <li v-for="item in database.recent_migrations" :key="item.version">
              <span class="ui-mono set-kv__wrap">{{ item.version }}</span>
              <span class="ui-text-xs">{{ item.applied_at ?? '—' }}</span>
            </li>
          </ul>
        </UiCard>

        <UiCard title="Folder" description="Berkas yang dibaca proses ini.">
          <dl class="set-kv">
            <div>
              <dt>Storage</dt>
              <dd>
                <span class="ui-mono set-kv__wrap">{{ storage.path }}</span>
                <UiBadge :variant="storage.writable ? 'success' : 'danger'" plain>
                  {{ storage.writable ? 'dapat ditulis' : 'tidak dapat ditulis' }}
                </UiBadge>
              </dd>
            </div>
            <div>
              <dt>Berkas di storage</dt>
              <dd>
                {{ formatNumber(storage.files) }} berkas · {{ formatBytes(storage.bytes) }}
                <span v-if="storage.truncated" class="ui-text-xs">(dihitung sebagian)</span>
              </dd>
            </div>
            <div>
              <dt>Folder web</dt>
              <dd class="ui-mono set-kv__wrap">{{ web.dir }}</dd>
            </div>
            <div>
              <dt>Build frontend</dt>
              <dd>
                {{ web.index_built_at ?? 'belum ada' }}
                <span class="cell-sub">{{ formatNumber(web.assets) }} aset</span>
              </dd>
            </div>
          </dl>

          <UiAlert v-if="!web.exists" variant="warning" title="Frontend belum dibangun">
            Jalankan <span class="ui-mono">cd web; npm run build</span> agar aplikasi menyajikan
            antarmuka.
          </UiAlert>
        </UiCard>
      </div>
    </template>
  </div>
</template>
