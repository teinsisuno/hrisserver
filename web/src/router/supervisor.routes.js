// Route engine supervisor. Modul audit dipasang pada fase F5; untuk sekarang
// hanya halaman status agar ruang kerja tidak menautkan halaman yang belum ada.
export default [
  {
    path: '/supervisor',
    component: () => import('@/layouts/Supervisor/SupervisorLayout.vue'),
    meta: { requiresAuth: true, engine: 'supervisor' },
    children: [
      { path: '', redirect: '/supervisor/dashboard' },
      {
        path: 'dashboard',
        name: 'supervisor.dashboard',
        component: () => import('@/pages/supervisor/dashboard/index.vue'),
        meta: { title: 'Dashboard', resource: 'sup.dashboard' },
      },
    ],
  },
]
