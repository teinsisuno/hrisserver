import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import { installUi } from './components'
import router from './router'
import { useAuthStore } from './stores/auth'
import { useEngineStore } from './stores/engine'

import '@/styles/tokens.css'
import '@/styles/components.css'
import '@/styles/app.css'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)
installUi(app)

// v-can:create="'employee'" → elemen tidak dirender bila bit tidak ada.
// Aksi yang butuh tombol (disabled + alasan) memakai UiActionButton.
app.directive('can', {
  mounted(element, binding) {
    const auth = useAuthStore(pinia)
    const engine = useEngineStore(pinia)
    const bit = binding.arg || 'view'
    if (!auth.can(binding.value, bit, engine.active)) {
      element.parentNode?.removeChild(element)
    }
  },
})

app.mount('#app')
