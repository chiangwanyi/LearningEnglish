// 题库与派生索引。
//
// 数据源是后端 /api/bank：Go 启动时读 data/meta.json + data/sentences.csv，
// 校验后整份发给前端。题库不再打进前端包，所以页面必须连上后端才能练习，
// 好处是 data/ 只有一份，改完重启后端就生效，不会出现「包里还是旧句子」。
import { apiBase } from './api'
import type { BankData, CellInfo, LabelItem, Sentence } from '@/types'

export let DATA: BankData = {
  meta: { title: '', model: '', version: '', note: '' },
  times: [],
  aspects: [],
  cells: [],
  sentences: [],
}
export let TIMES: LabelItem[] = []
export let ASPECTS: LabelItem[] = []
export let BANK: Sentence[] = []
export let CELLS: CellInfo[] = []
export let ALL_KEYS: string[] = []
export let WORD_POOL: string[] = []

export const cellKey = (time: string, aspect: string): string => `${time}.${aspect}`

const formulaMap = new Map<string, string>()
const noteMap = new Map<string, string>()
const countMap = new Map<string, number>()
const grammarTags = new Set<string>()

/** 从后端拉题库并重建全部派生索引。必须在挂载应用之前 await 一次。 */
export async function initBank(): Promise<void> {
  let res: Response
  try {
    res = await fetch(apiBase() + '/api/bank', { headers: { Accept: 'application/json' } })
  } catch {
    throw new Error('连不上后端，题库加载失败。')
  }
  if (!res.ok) throw new Error(`题库加载失败：HTTP ${res.status}`)

  const data = (await res.json()) as BankData
  if (!Array.isArray(data.sentences) || data.sentences.length === 0) {
    throw new Error('后端返回的题库是空的。')
  }

  DATA = data
  TIMES = data.times
  ASPECTS = data.aspects
  BANK = data.sentences

  formulaMap.clear()
  noteMap.clear()
  countMap.clear()
  grammarTags.clear()
  for (const cell of data.cells) {
    formulaMap.set(cellKey(cell.time, cell.aspect), cell.formula)
    noteMap.set(cellKey(cell.time, cell.aspect), cell.note)
    grammarTags.add(cell.tag)
  }
  for (const item of BANK) {
    const key = cellKey(item.time, item.aspect)
    countMap.set(key, (countMap.get(key) ?? 0) + 1)
  }

  CELLS = TIMES.flatMap((t) =>
    ASPECTS.map((a) => ({
      t: t.key,
      a: a.key,
      key: cellKey(t.key, a.key),
      label: `${t.zh} · ${a.zh}`,
      formula: formula(t.key, a.key),
    })),
  )
  ALL_KEYS = CELLS.map((c) => c.key)

  WORD_POOL = Array.from(new Set(BANK.flatMap((item) => tokenize(item.en))))
}

/** "past.perfect" → "had done" */
export const formula = (time: string, aspect: string): string =>
  formulaMap.get(cellKey(time, aspect)) ?? ''

export const cellNote = (time: string, aspect: string): string =>
  noteMap.get(cellKey(time, aspect)) ?? ''

/** 去掉语法标签，剩下的是主题标签（如「旅游问路」），用于界面上的小标记 */
export const topicTags = (item: Sentence): string[] =>
  item.tags.filter((tag) => !grammarTags.has(tag))

export const cellCount = (time: string, aspect: string): number =>
  countMap.get(cellKey(time, aspect)) ?? 0

export const timeZh = (key: string): string =>
  TIMES.find((t) => t.key === key)?.zh ?? key

export const aspectZh = (key: string): string =>
  ASPECTS.find((a) => a.key === key)?.zh ?? key

export const cellLabel = (time: string, aspect: string): string =>
  `${timeZh(time)} · ${aspectZh(aspect)}`

/** 词块归一化：统一小写 + 缩写展开。
 *  "I'm" / "She's" / "won't" 会把主语和助动词焊死在一块，词块本身就是提示。 */
const EXPAND: Record<string, string[]> = {
  "i'm": ['i', 'am'],
  "i've": ['i', 'have'],
  "i'll": ['i', 'will'],
  "i'd": ['i', 'had'],
  "you're": ['you', 'are'],
  "we're": ['we', 'are'],
  "they're": ['they', 'are'],
  "he's": ['he', 'is'],
  "she's": ['she', 'has'],
  "he'll": ['he', 'will'],
  "she'll": ['she', 'will'],
  "it's": ['it', 'is'],
  "that's": ['that', 'is'],
  "won't": ['will', 'not'],
  "wouldn't": ['would', 'not'],
  "can't": ['can', 'not'],
  "couldn't": ['could', 'not'],
  "don't": ['do', 'not'],
  "doesn't": ['does', 'not'],
  "didn't": ['did', 'not'],
  "isn't": ['is', 'not'],
  "aren't": ['are', 'not'],
  "wasn't": ['was', 'not'],
  "weren't": ['were', 'not'],
  "haven't": ['have', 'not'],
  "hasn't": ['has', 'not'],
  "hadn't": ['had', 'not'],
}

export function tokenize(en: string): string[] {
  const rawWords = en
    .replace(/[.,!?;:"“”]/g, ' ')
    .split(/\s+/)
    .filter(Boolean)

  const out: string[] = []
  for (const word of rawWords) {
    const key = word.toLowerCase()
    const expanded = Object.prototype.hasOwnProperty.call(EXPAND, key) ? EXPAND[key] : undefined
    if (expanded) out.push(...expanded)
    else out.push(key)
  }
  return out
}

export function shuffle<T>(arr: readonly T[]): T[] {
  const a = arr.slice()
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
}

export function exampleFor(cell: CellInfo | null): Sentence | null {
  if (!cell) return null
  return BANK.find((item) => item.time === cell.t && item.aspect === cell.a) ?? null
}
