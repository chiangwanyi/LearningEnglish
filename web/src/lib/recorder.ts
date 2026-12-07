// 一轮练习的采集器。作答一条条攒着，结束后整轮提交：
// 一个请求就是一轮完整记录，后端那边天然原子，不会出现「有半轮没半轮」。
import { loadOutbox, saveOutbox, flushOutbox } from './api'
import type { AttemptInput, SessionConfig, SessionPayload } from '@/types'

interface Recorder {
  mode: 'sentence' | 'drill'
  config: SessionConfig
  startedAt: string
  startedMs: number
  attempts: AttemptInput[]
}

let rec: Recorder | null = null

export function recStart(mode: 'sentence' | 'drill', config: SessionConfig): void {
  rec = {
    mode,
    config,
    startedAt: new Date().toISOString(),
    startedMs: Date.now(),
    attempts: [],
  }
}

export function recAttempt(attempt: AttemptInput): void {
  if (!rec) return
  rec.attempts.push({ ...attempt, at: new Date().toISOString() })
}

export function recActive(): boolean {
  return rec !== null
}

export function recEnd(completed: boolean): void {
  if (!rec) return
  const payload: SessionPayload = {
    mode: rec.mode,
    config: rec.config,
    started_at: rec.startedAt,
    finished_at: new Date().toISOString(),
    duration_ms: Date.now() - rec.startedMs,
    completed,
    attempts: rec.attempts,
  }
  const empty = rec.attempts.length === 0
  rec = null
  if (empty) return
  saveOutbox(loadOutbox().concat([payload]))
  void flushOutbox()
}
