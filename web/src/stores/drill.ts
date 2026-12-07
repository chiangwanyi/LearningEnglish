import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'
import {
  ASPECTS,
  CELLS,
  TIMES,
  aspectZh as aspectZhOf,
  exampleFor,
  shuffle,
  timeZh as timeZhOf,
} from '@/lib/bank'
import { recAttempt, recEnd, recStart } from '@/lib/recorder'
import { accuracyColor } from '@/lib/format'
import type { CellInfo, DrillDirection, DrillQuestion, DrillScope, Sentence } from '@/types'
import { useAppStore } from './app'

export const DRILL_DIRS: { v: DrillDirection; l: string }[] = [
  { v: 'zh2en', l: '中文 → 结构' },
  { v: 'en2zh', l: '结构 → 中文' },
  { v: 'mix', l: '混合' },
]

export const DRILL_SCOPES: { v: DrillScope; l: string }[] = [
  { v: 'all', l: '全部 12 格' },
  { v: 'past', l: '只练过去' },
  { v: 'present', l: '只练现在' },
  { v: 'future', l: '只练将来' },
]

export const useDrillStore = defineStore('drill', () => {
  const app = useAppStore()

  const drillDir = ref<DrillDirection>('mix')
  const drillScope = ref<DrillScope>('all')
  const drillCount = ref(12)

  const dQueue = ref<DrillQuestion[]>([])
  const dIdx = ref(0)
  const dDone = ref(false)
  const dChosen = ref<string | null>(null)
  const dStats = reactive({ correct: 0, wrong: 0 })
  const dWrong = ref<CellInfo[]>([])

  const drillCells = computed<CellInfo[]>(() =>
    CELLS.filter((c) => drillScope.value === 'all' || c.t === drillScope.value),
  )
  const drillCellCount = computed(() => drillCells.value.length)
  const dCur = computed<DrillQuestion | null>(() => dQueue.value[dIdx.value] ?? null)

  const drillProgress = computed(() => {
    if (!dQueue.value.length) return 0
    const done = dIdx.value + (dDone.value ? 1 : 0)
    return Math.round((done / dQueue.value.length) * 100)
  })

  const dTotal = computed(() => dStats.correct + dStats.wrong)
  const dAccuracy = computed(() =>
    dTotal.value === 0 ? 0 : Math.round((dStats.correct / dTotal.value) * 100),
  )
  const dScoreColor = computed(() => accuracyColor(dAccuracy.value))

  const uniqueWrong = computed<CellInfo[]>(() => {
    const seen = new Set<string>()
    return dWrong.value.filter((c) => {
      if (seen.has(c.key)) return false
      seen.add(c.key)
      return true
    })
  })

  const chosenText = computed(() => {
    if (!dChosen.value || !dCur.value) return ''
    const opt = dCur.value.opts.find((x) => x.key === dChosen.value)
    return opt ? optText(opt, dCur.value.dir) : ''
  })

  function timeZh(key: string): string {
    return timeZhOf(key)
  }

  function aspectZh(key: string): string {
    return aspectZhOf(key)
  }

  function shortAspect(aspect: { zh: string }): string {
    return aspect.zh.replace('体', '')
  }

  function optText(cell: CellInfo, dir: 'zh2en' | 'en2zh'): string {
    return dir === 'zh2en' ? cell.formula : cell.label
  }

  function optClass(opt: CellInfo): string {
    if (!dDone.value || !dCur.value) return ''
    if (opt.key === dCur.value.answerKey) return 'ok'
    if (opt.key === dChosen.value) return 'bad'
    return 'dim'
  }

  function exampleOf(cell: CellInfo | null): Sentence | null {
    return exampleFor(cell)
  }

  function makeDrillQuestion(cell: CellInfo, dir: 'zh2en' | 'en2zh'): DrillQuestion {
    const others = CELLS.filter((c) => c.key !== cell.key)
    const sameTime = shuffle(others.filter((c) => c.t === cell.t))
    const sameAspect = shuffle(others.filter((c) => c.a === cell.a))
    const picks: CellInfo[] = []
    const push = (c: CellInfo | undefined): void => {
      if (c && !picks.some((p) => p.key === c.key)) picks.push(c)
    }

    // 干扰项优先取「同一时间、不同体」和「同一体、不同时间」——
    // 这两种恰恰是最容易混的邻居，随便抽四个选项就练不到辨别力。
    push(sameTime[0])
    push(sameTime[1])
    push(sameAspect[0])
    let guard = 0
    while (picks.length < 3 && guard++ < 30) push(shuffle(others)[0])

    const opts = shuffle([cell, ...picks.slice(0, 3)])
    return { cell, dir, opts, answerKey: cell.key }
  }

  function drillStart(): void {
    const cells = drillCells.value
    if (!cells.length) return

    // 格子循环出题：每轮打乱后整轮铺满，保证每个格子出现次数相差不超过 1
    let pool: CellInfo[] = []
    while (pool.length < drillCount.value) pool = pool.concat(shuffle(cells))
    pool = pool.slice(0, drillCount.value)

    let dirs: ('zh2en' | 'en2zh')[]
    if (drillDir.value === 'mix') {
      const first: 'zh2en' | 'en2zh' = Math.random() < 0.5 ? 'zh2en' : 'en2zh'
      const second: 'zh2en' | 'en2zh' = first === 'zh2en' ? 'en2zh' : 'zh2en'
      dirs = pool.map((_, i) => (i % 2 === 0 ? first : second))
    } else {
      dirs = pool.map(() => drillDir.value as 'zh2en' | 'en2zh')
    }

    dQueue.value = pool.map((c, i) => makeDrillQuestion(c, dirs[i]))
    dIdx.value = 0
    dDone.value = false
    dChosen.value = null
    dStats.correct = 0
    dStats.wrong = 0
    dWrong.value = []
    app.go('drill-quiz')
    recStart('drill', {
      direction: drillDir.value,
      scope: drillScope.value,
      count: drillCount.value,
    })
  }

  function drillChoose(opt: CellInfo): void {
    if (dDone.value || !dCur.value) return
    dDone.value = true
    dChosen.value = opt.key

    const cell = dCur.value.cell
    const zh2en = dCur.value.dir === 'zh2en'
    recAttempt({
      kind: 'cell',
      key: cell.key,
      time: cell.t,
      aspect: cell.a,
      zh: cell.label,
      en: cell.formula,
      prompt: zh2en ? cell.label : cell.formula,
      answer: zh2en ? cell.formula : cell.label,
      given: optText(opt, dCur.value.dir),
      ok: opt.key === dCur.value.answerKey,
      hinted: false,
    })

    if (opt.key === dCur.value.answerKey) {
      dStats.correct += 1
    } else {
      dStats.wrong += 1
      dWrong.value.push(dCur.value.cell)
    }
  }

  function drillNext(): void {
    if (!dDone.value) return
    if (dIdx.value === dQueue.value.length - 1) {
      recEnd(true)
      app.go('drill-result')
    } else {
      dIdx.value += 1
      dDone.value = false
      dChosen.value = null
    }
  }

  return {
    // 常量给模板用
    times: TIMES,
    aspects: ASPECTS,

    drillDir,
    drillScope,
    drillCount,
    dQueue,
    dIdx,
    dDone,
    dChosen,
    dStats,
    dWrong,

    drillCells,
    drillCellCount,
    dCur,
    drillProgress,
    dAccuracy,
    dScoreColor,
    uniqueWrong,
    chosenText,

    timeZh,
    aspectZh,
    shortAspect,
    optText,
    optClass,
    exampleOf,
    drillStart,
    drillChoose,
    drillNext,
  }
})
