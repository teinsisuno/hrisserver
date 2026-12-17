import { useAuthStore } from '@/stores/auth'
import { useEngineStore } from '@/stores/engine'

// Satu tempat untuk pertanyaan "boleh atau tidak" di UI. Backend tetap
// memeriksa ulang; ini hanya agar tampilan tidak menawarkan aksi terlarang.
export function usePermission() {
  const auth = useAuthStore()
  const engine = useEngineStore()

  const can = (resource, bit = 'view') => auth.can(resource, bit, engine.active)

  return {
    can,
    canView: (resource) => can(resource, 'view'),
    canCreate: (resource) => can(resource, 'create'),
    canUpdate: (resource) => can(resource, 'update'),
    canDelete: (resource) => can(resource, 'delete'),
    // Aksi proses/generate/sync dianggap butuh C atau U (arsitektur §3.3).
    canProcess: (resource) => can(resource, 'create') || can(resource, 'update'),
  }
}
