// Route engine core. Setiap halaman menyatakan resource izinnya; guard
// memeriksa bit View sebelum halaman dirender.
export default [
  {
    path: '/admin',
    component: () => import('@/layouts/Admin/AdminLayout.vue'),
    meta: { requiresAuth: true, engine: 'core' },
    children: [
      { path: '', redirect: '/admin/dashboard' },
      {
        path: 'dashboard',
        name: 'core.dashboard',
        component: () => import('@/pages/admin/dashboard/index.vue'),
        meta: { title: 'Dashboard', resource: 'dashboard' },
      },
      {
        path: 'organization/work-base',
        name: 'core.organization.work-base',
        component: () => import('@/pages/admin/organization/work-base/index.vue'),
        meta: { title: 'Work Base', resource: 'work_base' },
      },
      {
        path: 'organization/titik-absen',
        name: 'core.organization.titik-absen',
        component: () => import('@/pages/admin/organization/titik-absen/index.vue'),
        meta: { title: 'Titik Absen', resource: 'work_base.point' },
      },
      {
        path: 'organization/bagian',
        name: 'core.organization.bagian',
        component: () => import('@/pages/admin/organization/bagian/index.vue'),
        meta: { title: 'Bagian', resource: 'department' },
      },
      {
        path: 'organization/jabatan',
        name: 'core.organization.jabatan',
        component: () => import('@/pages/admin/organization/jabatan/index.vue'),
        meta: { title: 'Jabatan', resource: 'position' },
      },
      {
        path: 'organization/golongan-gaji',
        name: 'core.organization.golongan-gaji',
        component: () => import('@/pages/admin/organization/golongan-gaji/index.vue'),
        meta: { title: 'Golongan Gaji', resource: 'salary_grade' },
      },
      {
        path: 'schedule/kalender',
        name: 'core.schedule.kalender',
        component: () => import('@/pages/admin/schedule/kalender/index.vue'),
        meta: { title: 'Kalender & Hari Libur', resource: 'schedule.calendar' },
      },
      {
        path: 'schedule/kalender/:id',
        name: 'core.schedule.kalender.detail',
        component: () => import('@/pages/admin/schedule/kalender/detail/[id].vue'),
        meta: { title: 'Detail Kalender', resource: 'schedule.calendar' },
      },
      {
        path: 'employee/daftar-karyawan',
        name: 'core.employee.index',
        component: () => import('@/pages/admin/employee/daftar-karyawan/index.vue'),
        meta: { title: 'Daftar Karyawan', resource: 'employee' },
      },
      {
        path: 'employee/daftar-karyawan/tambah',
        name: 'core.employee.create',
        component: () => import('@/pages/admin/employee/daftar-karyawan/tambah.vue'),
        meta: { title: 'Tambah Karyawan', resource: 'employee' },
      },
      {
        path: 'employee/daftar-karyawan/import',
        name: 'core.employee.import',
        component: () => import('@/pages/admin/employee/daftar-karyawan/import.vue'),
        meta: { title: 'Impor Karyawan', resource: 'employee.import' },
      },
      {
        path: 'employee/daftar-karyawan/detail/:id',
        name: 'core.employee.detail',
        component: () => import('@/pages/admin/employee/daftar-karyawan/detail/[id].vue'),
        meta: { title: 'Profil Karyawan', resource: 'employee' },
      },
      {
        path: 'employee/pengelolaan',
        name: 'core.employee.management',
        component: () => import('@/pages/admin/employee/pengelolaan/index.vue'),
        meta: { title: 'Pengelolaan Karyawan', resource: 'employee.movement' },
      },
      {
        path: 'employee/daftar-karyawan/:id/ubah',
        name: 'core.employee.edit',
        component: () => import('@/pages/admin/employee/daftar-karyawan/[id]/ubah.vue'),
        meta: { title: 'Ubah Karyawan', resource: 'employee' },
      },
      {
        path: 'master/referensi',
        name: 'core.master.referensi',
        component: () => import('@/pages/admin/master/referensi/index.vue'),
        meta: { title: 'Referensi', resource: 'reference' },
      },
      {
        path: 'platform/pengguna',
        name: 'core.platform.pengguna',
        component: () => import('@/pages/admin/platform/pengguna/index.vue'),
        meta: { title: 'Pengguna', resource: 'user' },
      },
      {
        path: 'platform/role',
        name: 'core.platform.role',
        component: () => import('@/pages/admin/platform/role/index.vue'),
        meta: { title: 'Role & Izin', resource: 'role' },
      },
      {
        path: 'setting/profil-cabang',
        name: 'core.setting.profil-cabang',
        component: () => import('@/pages/admin/setting/profil-cabang/index.vue'),
        meta: { title: 'Profil Cabang', resource: 'branch.profile' },
      },
      {
        path: 'setting/instalasi',
        name: 'core.setting.instalasi',
        component: () => import('@/pages/admin/setting/instalasi/index.vue'),
        meta: { title: 'Identitas Instalasi', resource: 'instance' },
      },
    ],
  },
]
