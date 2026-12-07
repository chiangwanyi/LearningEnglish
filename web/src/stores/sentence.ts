import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'
import { BANK, WORD_POOL, shuffle, tokenize, topicTags } from '@/lib/bank'
import { recAttempt, recEnd, recStart } from '@/lib/recorder'
import { accuracyColor } from '@/lib/format'
import type { AnswerStatus, Question, Sentence, Tile, WrongSentence } from '@/types'
import { useAppStore } from './app'

let uid = 0

export const useSentenceStore = defineStore('sentence', () => {
  const app = useAppStore()

  // ---- 设置：只有句数和干扰词，不再选时间 × 体 ----
  const count = ref(10)
  const distract = ref(3)

  // ---- 答题 ----
  const queue = ref<Sentence[]>([])
  const idx = ref(0)
  const q = ref<Question | null>(null)
  const picked = ref<Tile[]>([])
  const status = ref<AnswerStatus>('answering')
  const stats = reactive({ correct: 0, wrong: 0 })
  const wrongList = ref<WrongSentence[]>([])
  const hinted = ref(false)

  /** 题库全部句子，造句模式不按格子筛选 */
  const poolSize = computed(() => BANK.length)

  const progressPct = computed(() => {
    if (!queue.value.length) return 0
    const done = idx.value + (status.value === 'answering' ? 0 : 1)
    return Math.round((done / queue.value.length) * 100)
  })

  const isLast = computed(() => idx.value === queue.value.length - 1)

  const total = computed(() => stats.correct + stats.wrong)
  const accuracy = computed(() =>
    total.value === 0 ? 0 : Math.round((stats.correct / total.value) * 100),
  )
  const scoreColor = computed(() => accuracyColor(accuracy.value))

  function resetRound(): void {
    idx.value = 0
    stats.correct = 0
    stats.wrong = 0
    wrongList.value = []
    status.value = 'answering'
    picked.value = []
  }

  function loadQuestion(): void {
    const item = queue.value[idx.value]
    if (!item) return
    const answer = tokenize(item.en)
    const used = new Set(answer)
    const candidates = WORD_POOL.filter((w) => !used.has(w))
    const distractors = shuffle(candidates).slice(0, distract.value)

    const tiles = shuffle(
      answer
        .map((w) => ({ id: `t${++uid}`, text: w }))
        .concat(distractors.map((w) => ({ id: `t${++uid}`, text: w }))),
    )

    q.value = { item, answer, tiles }
    picked.value = []
    status.value = 'answering'
    hinted.value = false
  }

  /** 从全部题库随机抽句子，不再限定某个时间 × 体 */
  function start(): void {
    if (!BANK.length) return
    queue.value = shuffle(BANK).slice(0, Math.min(count.value, BANK.length))
    resetRound()
    app.go('quiz')
    loadQuestion()
    recStart('sentence', {
      count: queue.value.length,
      distract: distract.value,
    })
  }

  /** 单句重练：直接把队列换成这一句，题数写 1，别让统计口径失真 */
  function startSingle(item: Sentence): void {
    count.value = 1
    queue.value = [item]
    resetRound()
    app.go('quiz')
    loadQuestion()
    recStart('sentence', { count: 1, distract: distract.value })
  }

  function isUsed(id: string): boolean {
    return picked.value.some((p) => p.id === id)
  }

  function pick(tile: Tile): void {
    if (status.value !== 'answering') return
    if (isUsed(tile.id)) return
    picked.value.push(tile)
  }

  function unpick(index: number): void {
    if (status.value !== 'answering') return
    picked.value.splice(index, 1)
  }

  function popPicked(): void {
    if (status.value !== 'answering') return
    picked.value.pop()
  }

  function clearAnswer(): void {
    if (status.value !== 'answering') return
    picked.value = []
  }

  function hint(): void {
    if (status.value !== 'answering' || !q.value) return
    const first = q.value.answer[0]
    const tile = q.value.tiles.find((t) => t.text === first && !isUsed(t.id))
    if (tile) picked.value.push(tile)
    hinted.value = true
  }

  function check(): void {
    if (!q.value || !picked.value.length) return
    const mine = picked.value.map((p) => p.text)
    const answer = q.value.answer
    const ok = mine.length === answer.length && mine.every((w, i) => w === answer[i])

    // 答错也记，而且要记用户实际拼出来的那一串：
    // 「知道该用 had done 但还是写成 did」和「完全不知道」是两种病。
    // 造句模式不关心格子，time/aspect 留空，后端只按句子归并错题。
    recAttempt({
      kind: 'sentence',
      key: q.value.item.zh,
      time: '',
      aspect: '',
      zh: q.value.item.zh,
      en: q.value.item.en,
      prompt: q.value.item.zh,
      answer: q.value.item.en,
      given: mine.join(' '),
      ok,
      hinted: hinted.value,
    })

    if (ok) {
      status.value = 'correct'
      stats.correct += 1
    } else {
      status.value = 'wrong'
      stats.wrong += 1
      wrongList.value.push({
        zh: q.value.item.zh,
        en: q.value.item.en,
        tags: topicTags(q.value.item),
      })
    }
  }

  function retry(): void {
    status.value = 'answering'
    picked.value = []
  }

  function next(): void {
    if (!queue.value.length) return
    if (isLast.value) {
      recEnd(true)
      app.go('result')
    } else {
      idx.value += 1
      loadQuestion()
    }
  }

  function backToSetup(): void {
    recEnd(false)
    app.go('setup')
  }

  return {
    count,
    distract,
    queue,
    idx,
    q,
    picked,
    status,
    stats,
    wrongList,
    hinted,
    poolSize,
    progressPct,
    isLast,
    accuracy,
    scoreColor,
    start,
    startSingle,
    isUsed,
    pick,
    unpick,
    popPicked,
    clearAnswer,
    hint,
    check,
    retry,
    next,
    backToSetup,
  }
})
