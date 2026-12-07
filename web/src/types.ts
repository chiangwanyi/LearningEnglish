// 与后端 JSON 一一对应的类型定义。改后端字段时同步改这里。

export interface LabelItem {
  key: string
  zh: string
  en: string
}

export interface CellMeta {
  time: string
  aspect: string
  formula: string
  note: string
  /** 语法标签，如「现在进行时」；CSV 的 tag 列靠它对上格子 */
  tag: string
}

export interface Sentence {
  /** 由语法标签推导，不是 CSV 里的列 */
  time: string
  aspect: string
  zh: string
  en: string
  /** 原始标签：第一个是语法标签，其余是主题标签（如「旅游问路」） */
  tags: string[]
}

export interface BankData {
  meta: {
    title: string
    model: string
    version: string
    note: string
  }
  times: LabelItem[]
  aspects: LabelItem[]
  cells: CellMeta[]
  sentences: Sentence[]
}

/** 词块：id 只用于 v-for key 和判断是否已用过 */
export interface Tile {
  id: string
  text: string
}

export interface Question {
  item: Sentence
  answer: string[]
  tiles: Tile[]
}

export type AnswerStatus = 'answering' | 'correct' | 'wrong'

export interface WrongSentence {
  zh: string
  en: string
  /** 提交后才展示的结构标签（已去掉语法标签） */
  tags: string[]
}

/** 12 格里的一个格子，key = "past.perfect" */
export interface CellInfo {
  t: string
  a: string
  key: string
  label: string
  formula: string
}

export type DrillDirection = 'zh2en' | 'en2zh' | 'mix'
export type DrillScope = 'all' | 'past' | 'present' | 'future'

export interface DrillQuestion {
  cell: CellInfo
  dir: 'zh2en' | 'en2zh'
  opts: CellInfo[]
  answerKey: string
}

// ---------------- 后端接口 ----------------

export interface AttemptInput {
  kind: 'sentence' | 'cell'
  /** 句子题 = 中文原句；格子题 = past.perfect */
  key: string
  time: string
  aspect: string
  zh?: string
  en?: string
  prompt: string
  answer: string
  given: string
  ok: boolean
  hinted: boolean
  at?: string
}

export interface SessionConfig {
  cells?: string[]
  count?: number
  distract?: number
  direction?: string
  scope?: string
}

export interface SessionPayload {
  mode: 'sentence' | 'drill'
  config: SessionConfig
  started_at: string
  finished_at: string
  duration_ms: number
  completed: boolean
  attempts: AttemptInput[]
}

export interface DayStat {
  date: string
  sessions: number
  questions: number
  correct: number
  accuracy: number
}

export interface CellStat {
  time: string
  aspect: string
  questions: number
  correct: number
  accuracy: number
  wrong_count: number
  open_wrongs: number
}

export interface WrongEntry {
  kind: 'sentence' | 'cell'
  key: string
  time: string
  aspect: string
  zh?: string
  en?: string
  total: number
  wrong_count: number
  correct_streak: number
  mastered: boolean
  first_wrong_at: string
  last_wrong_at: string
  last_seen_at: string
}

export interface Overview {
  sessions: number
  completed_sessions: number
  questions: number
  correct: number
  wrong: number
  accuracy: number
  today_questions: number
  today_correct: number
  today_accuracy: number
  streak_days: number
  wrong_open: number
  wrong_total: number
  mastered_total: number
  first_recorded_at?: string
  last_recorded_at?: string
  by_day: DayStat[]
  by_cell: CellStat[]
  top_wrong: WrongEntry[]
}

export interface HistorySession {
  id: string
  mode: string
  started_at: string
  finished_at: string
  duration_ms: number
  total: number
  correct: number
  wrong: number
  accuracy: number
  completed: boolean
}

export interface ReviewCache {
  at: string
  overview: Overview
  wrongs: WrongEntry[]
  history: HistorySession[]
}
