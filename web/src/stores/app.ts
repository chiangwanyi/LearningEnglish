import { defineStore } from 'pinia'
import { ref } from 'vue'

export type Screen =
  | 'setup'
  | 'quiz'
  | 'result'
  | 'drill'
  | 'drill-quiz'
  | 'drill-result'
  | 'review'

export const useAppStore = defineStore('app', () => {
  const screen = ref<Screen>('setup')
  const toastMsg = ref('')
  let toastTimer: ReturnType<typeof setTimeout> | undefined

  function go(next: Screen): void {
    screen.value = next
  }

  function flash(msg: string): void {
    toastMsg.value = msg
    if (toastTimer) clearTimeout(toastTimer)
    toastTimer = setTimeout(() => {
      toastMsg.value = ''
    }, 2600)
  }

  return { screen, toastMsg, go, flash }
})
