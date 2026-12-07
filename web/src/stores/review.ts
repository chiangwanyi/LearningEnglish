import { defineStore } from 'pinia'
import { ref } from 'vue'
import { BANK } from '@/lib/bank'
import {
  DEFAULT_API,
  apiBase,
  apiFetch,
  flushOutbox,
  loadOutbox,
  readCache,
  saveApiBase,
  writeCache,
} from '@/lib/api'
import type { HistorySession, Overview, WrongEntry } from '@/types'
import { useAppStore } from './app'
import { useSentenceStore } from './sentence'

export const useReviewStore = defineStore('review', () => {
  const app = useAppStore()
  const sentence = useSentenceStore()

  const online = ref(false)
  const apiInput = ref(apiBase())
  const defaultApi = DEFAULT_API || `${location.protocol}//${location.host}`
  const outboxCount = ref(loadOutbox().length)
  const overview = ref<Overview | null>(null)
  const wrongs = ref<WrongEntry[]>([])
  const history = ref<HistorySession[]>([])
  const cacheAt = ref('')

  function applyCache(): void {
    const cached = readCache()
    if (!cached) return
    overview.value = cached.overview
    wrongs.value = cached.wrongs ?? []
    history.value = cached.history ?? []
    cacheAt.value = cached.at ?? ''
  }

  async function checkApi(reload = true): Promise<boolean> {
    try {
      await apiFetch('/api/health')
      online.value = true
      if (loadOutbox().length) await flushOutbox()
      outboxCount.value = loadOutbox().length
      if (reload) await loadReview()
      return true
    } catch {
      online.value = false
      outboxCount.value = loadOutbox().length
      return false
    }
  }

  function applyApi(): void {
    saveApiBase(apiInput.value)
    void checkApi(true)
  }

  function openReview(): void {
    app.go('review')
    applyCache()
    void checkApi(true)
  }

  async function loadReview(): Promise<void> {
    if (!online.value) return
    try {
      const [ov, wr, hs] = await Promise.all([
        apiFetch<Overview>('/api/stats/overview?days=14'),
        apiFetch<{ wrongs: WrongEntry[] }>('/api/wrongs?limit=100'),
        apiFetch<{ sessions: HistorySession[] }>('/api/sessions?limit=8'),
      ])
      overview.value = ov
      wrongs.value = wr.wrongs ?? []
      history.value = hs.sessions ?? []
      cacheAt.value = ''
      writeCache({
        at: new Date().toLocaleString('zh-CN'),
        overview: ov,
        wrongs: wrongs.value,
        history: history.value,
      })
    } catch {
      online.value = false
      applyCache()
    }
  }

  function barHeight(day: { questions: number }): number {
    const days = overview.value?.by_day ?? []
    const max = days.reduce((m, x) => Math.max(m, x.questions), 1)
    return day.questions ? 6 + Math.round((46 * day.questions) / max) : 2
  }

  /** 错句直接单独重练；旧的结构题记录不再按格子恢复，随机练一轮。 */
  function practiceWrong(w: WrongEntry): void {
    if (w.kind === 'cell') {
      app.flash('这是旧的结构题记录，随机练一轮吧。')
      sentence.start()
      return
    }
    const item = BANK.find((b) => b.zh === w.key)
    if (!item) {
      app.flash('题库里已经没有这句了（数据改过？）。')
      app.go('setup')
      return
    }
    sentence.startSingle(item)
  }

  function practiceAllWrong(): void {
    app.flash('从题库随机抽一轮。')
    sentence.start()
  }

  async function markMastered(w: WrongEntry): Promise<void> {
    if (!online.value) {
      app.flash('后端没连上，先把它跑起来。')
      return
    }
    try {
      await apiFetch('/api/wrongs/master', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ kind: w.kind, key: w.key, mastered: true }),
      })
      wrongs.value = wrongs.value.filter((x) => !(x.kind === w.kind && x.key === w.key))
      await loadReview()
    } catch (e) {
      app.flash(`标记失败：${e instanceof Error ? e.message : String(e)}`)
    }
  }

  return {
    online,
    apiInput,
    defaultApi,
    outboxCount,
    overview,
    wrongs,
    history,
    cacheAt,
    checkApi,
    applyApi,
    openReview,
    loadReview,
    barHeight,
    practiceWrong,
    practiceAllWrong,
    markMastered,
  }
})
