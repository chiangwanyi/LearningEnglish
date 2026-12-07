<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import SetupScreen from '@/components/screens/SetupScreen.vue'
import QuizScreen from '@/components/screens/QuizScreen.vue'
import ResultScreen from '@/components/screens/ResultScreen.vue'
import DrillSetupScreen from '@/components/screens/DrillSetupScreen.vue'
import DrillQuizScreen from '@/components/screens/DrillQuizScreen.vue'
import DrillResultScreen from '@/components/screens/DrillResultScreen.vue'
import ReviewScreen from '@/components/screens/ReviewScreen.vue'
import ToastBar from '@/components/ui/ToastBar.vue'
import { recActive, recEnd } from '@/lib/recorder'
import { useAppStore } from '@/stores/app'
import { useDrillStore } from '@/stores/drill'
import { useReviewStore } from '@/stores/review'
import { useSentenceStore } from '@/stores/sentence'

const app = useAppStore()
const sentence = useSentenceStore()
const drill = useDrillStore()
const review = useReviewStore()

function onKeydown(e: KeyboardEvent): void {
  if (app.screen === 'drill-quiz') {
    if (!drill.dCur) return
    if (e.key === 'Enter' && drill.dDone) {
      e.preventDefault()
      drill.drillNext()
    }
    return
  }
  if (app.screen !== 'quiz') return

  if (e.key === 'Enter') {
    e.preventDefault()
    if (sentence.status === 'answering') {
      if (sentence.picked.length) sentence.check()
    } else {
      sentence.next()
    }
  }
  if (e.key === 'Backspace' && sentence.status === 'answering' && sentence.picked.length) {
    e.preventDefault()
    sentence.popPicked()
  }
}

/** 练到一半关页面：整轮先落本机队列，下次打开自动补传，不算白练。 */
function onBeforeUnload(): void {
  if (recActive()) recEnd(false)
}

function onHashChange(): void {
  if (location.hash === '#review') review.openReview()
}

onMounted(() => {
  // 启动即探一次后端：连着就顺手把上次没传上去的记录补传。
  void review.checkApi(false)
  window.addEventListener('beforeunload', onBeforeUnload)
  window.addEventListener('hashchange', onHashChange)
  window.addEventListener('keydown', onKeydown)
  // 允许 #review 直接打开回顾页（书签/刷新后停在原处）
  onHashChange()
})

onBeforeUnmount(() => {
  window.removeEventListener('beforeunload', onBeforeUnload)
  window.removeEventListener('hashchange', onHashChange)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <SetupScreen v-if="app.screen === 'setup'" />
  <QuizScreen v-else-if="app.screen === 'quiz'" />
  <ResultScreen v-else-if="app.screen === 'result'" />
  <DrillSetupScreen v-else-if="app.screen === 'drill'" />
  <DrillQuizScreen v-else-if="app.screen === 'drill-quiz'" />
  <DrillResultScreen v-else-if="app.screen === 'drill-result'" />
  <ReviewScreen v-else-if="app.screen === 'review'" />

  <ToastBar v-if="app.toastMsg">{{ app.toastMsg }}</ToastBar>
</template>
