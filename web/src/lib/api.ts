// 练习记录：题库由后端提供（见 bank.ts），记录本身也走后端。
// 发送失败时整轮先进 localStorage 队列，连上后补传。
import type { ReviewCache, SessionPayload } from '@/types'

const API_KEY = 'tt.api'
const OUTBOX_KEY = 'tt.outbox'
const CACHE_KEY = 'tt.review.cache'

/** 由后端托管时同源，用相对路径；file:// 打开时只能显式指向本机端口。 */
export const DEFAULT_API = location.protocol === 'file:' ? 'http://127.0.0.1:8787' : ''

export function apiBase(): string {
  let saved: string | null = null
  try {
    saved = localStorage.getItem(API_KEY)
  } catch {
    saved = null
  }
  return (saved === null ? DEFAULT_API : saved).replace(/\/+$/, '')
}

export function saveApiBase(value: string): void {
  try {
    localStorage.setItem(API_KEY, value.trim().replace(/\/+$/, ''))
  } catch {
    /* 隐私模式下写不了 localStorage，忽略 */
  }
}

export async function apiFetch<T>(path: string, options?: RequestInit): Promise<T> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 6000)
  try {
    const res = await fetch(apiBase() + path, { ...options, signal: controller.signal })
    const text = await res.text()
    let data: unknown = null
    if (text) {
      try {
        data = JSON.parse(text)
      } catch {
        throw new Error('后端返回的不是 JSON')
      }
    }
    if (!res.ok) {
      const message =
        data && typeof data === 'object' && 'error' in data
          ? String((data as { error: unknown }).error)
          : `HTTP ${res.status}`
      throw new Error(message)
    }
    return data as T
  } finally {
    clearTimeout(timer)
  }
}

export function loadOutbox(): SessionPayload[] {
  try {
    const raw = JSON.parse(localStorage.getItem(OUTBOX_KEY) || '[]')
    return Array.isArray(raw) ? (raw as SessionPayload[]) : []
  } catch {
    return []
  }
}

export function saveOutbox(list: SessionPayload[]): void {
  try {
    localStorage.setItem(OUTBOX_KEY, JSON.stringify(list.slice(-200)))
  } catch {
    /* 队列写不进去就只留在内存，下次再说 */
  }
}

let flushing = false

/** 把本机排队的轮次挨条推给后端；推不动就留着，下次再试。 */
export async function flushOutbox(): Promise<void> {
  if (flushing) return
  flushing = true
  try {
    let list = loadOutbox()
    while (list.length) {
      try {
        await apiFetch('/api/sessions', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(list[0]),
        })
      } catch {
        break // 还是连不上，留着下次
      }
      list = list.slice(1)
      saveOutbox(list)
    }
  } finally {
    flushing = false
  }
}

export function readCache(): ReviewCache | null {
  try {
    const raw = localStorage.getItem(CACHE_KEY)
    return raw ? (JSON.parse(raw) as ReviewCache) : null
  } catch {
    return null
  }
}

export function writeCache(cache: ReviewCache): void {
  try {
    localStorage.setItem(CACHE_KEY, JSON.stringify(cache))
  } catch {
    /* 缓存不是必需品 */
  }
}
