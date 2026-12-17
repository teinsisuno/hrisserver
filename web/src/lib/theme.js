// Tema terang/gelap: kelas `dark` di <html>, disimpan di localStorage.
import { ref } from 'vue'

const STORAGE_KEY = 'theme'

const isDark = ref(document.documentElement.classList.contains('dark'))

function apply(dark) {
  document.documentElement.classList.toggle('dark', dark)
  localStorage.setItem(STORAGE_KEY, dark ? 'dark' : 'light')
  isDark.value = dark
}

export function useTheme() {
  return {
    isDark,
    toggle: () => apply(!isDark.value),
    set: apply,
  }
}
