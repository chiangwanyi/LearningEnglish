<script setup lang="ts">
import { computed } from 'vue'
import ScreenShell from '@/components/ui/ScreenShell.vue'
import CardPanel from '@/components/ui/CardPanel.vue'
import TabsNav from '@/components/ui/TabsNav.vue'
import HeroBlock from '@/components/ui/HeroBlock.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import SegmentedControl from '@/components/ui/SegmentedControl.vue'
import { useAppStore } from '@/stores/app'
import { useReviewStore } from '@/stores/review'
import { useSentenceStore } from '@/stores/sentence'

const app = useAppStore()
const sentence = useSentenceStore()
const review = useReviewStore()

const countOptions = [5, 10, 15, 20, 30].map((n) => ({ v: String(n), l: `${n} 句` }))
const distractOptions = [
  { v: '0', l: '无（入门）' },
  { v: '3', l: '3 个' },
  { v: '6', l: '6 个' },
  { v: '9', l: '9 个（地狱）' },
]

const countValue = computed({
  get: () => String(sentence.count),
  set: (v: string) => {
    sentence.count = Number(v)
  },
})
const distractValue = computed({
  get: () => String(sentence.distract),
  set: (v: string) => {
    sentence.distract = Number(v)
  },
})

function onTab(tab: 'sentence' | 'drill' | 'review'): void {
  if (tab === 'drill') app.go('drill')
  else if (tab === 'review') review.openReview()
}
</script>

<template>
  <ScreenShell screen="setup">
    <TabsNav active="sentence" @select="onTab" />

    <HeroBlock title="造句训练">
      随机抽句。看中文，用词块拼出英文，提交之后才告诉你这句考的是什么。
    </HeroBlock>

    <CardPanel>
      <div class="mb-[22px]">
        <div class="mb-2.5 flex flex-wrap items-baseline gap-2 text-[13px] font-semibold text-ink">
          本轮句数<span class="text-[12px] font-normal text-muted">从题库里随机抽</span>
        </div>
        <SegmentedControl v-model="countValue" :options="countOptions" />
      </div>

      <div class="mb-[22px]">
        <div class="mb-2.5 flex flex-wrap items-baseline gap-2 text-[13px] font-semibold text-ink">
          干扰词<span class="text-[12px] font-normal text-muted">混进词库的错误选项</span>
        </div>
        <SegmentedControl v-model="distractValue" :options="distractOptions" />
      </div>

      <div class="mt-[18px] flex flex-wrap items-center gap-2.5">
        <BaseButton data-role="start" :disabled="sentence.poolSize === 0" @click="sentence.start()">
          开始训练
        </BaseButton>
        <span class="text-[13px] text-muted">题库 {{ sentence.poolSize }} 句</span>
      </div>

      <div class="mt-2 text-[12.5px] leading-[1.7] text-muted">
        词块统一小写，I'm / She's / won't 这类缩写拆成完整形式——助动词得自己选。
      </div>
    </CardPanel>
  </ScreenShell>
</template>
