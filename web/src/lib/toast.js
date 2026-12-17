// Antrean toast sederhana; dipakai lewat composable useToast().
import { reactive } from 'vue'

let nextId = 1

export const toasts = reactive([])

export function dismiss(id) {
  const index = toasts.findIndex((item) => item.id === id)
  if (index >= 0) toasts.splice(index, 1)
}

export function notify(message, type = 'info', duration = 3200) {
  const id = nextId++
  toasts.push({ id, message, type })
  window.setTimeout(() => dismiss(id), duration)
  return id
}

export const toast = {
  success: (message) => notify(message, 'success'),
  error: (message) => notify(message, 'danger'),
  info: (message) => notify(message, 'info'),
}
