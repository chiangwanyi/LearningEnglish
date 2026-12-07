<script setup lang="ts">
import ScreenShell from '@/components/ui/ScreenShell.vue'
import CardPanel from '@/components/ui/CardPanel.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import TagPill from '@/components/ui/TagPill.vue'
import { useAppStore } from '@/stores/app'
import { useDrillStore } from '@/stores/drill'
import { useReviewStore } from '@/stores/review'

const app = useAppStore()
const drill = useDrillStore()
const review = useReviewStore()

const cardLabel =
  'mb-3 flex flex-wrap items-center gap-2 text-[11px] font-semibold uppercase tracking-[1.2px] text-muted max-[620px]:mb-2.5'
</script>

<template>
  <ScreenShell screen="drill-result">
    <div class="flex flex-col gap-4 max-[620px]:gap-3">
      <CardPanel>
        <div class="mb-1.5 flex items-baseline gap-2.5">
          <span
            class="text-[56px] font-bold leading-none tracking-[-2px] max-[620px]:text-[48px]"
            :style="{ color: drill.dScoreColor }"
          >
            {{ drill.dAccuracy }}
          </span>
          <span class="text-[20px] font-medium text-muted">% 正确率</span>
        </div>
        <div class="text-[14px] text-muted">
          答对 {{ drill.dStats.correct }} 题，答错 {{ drill.dStats.wrong }} 题，共
          {{ drill.dQueue.length }} 题。
        </div>
        <div class="mt-[18px] flex flex-wrap items-center gap-2.5">
          <BaseButton @click="drill.drillStart()">再练一轮</BaseButton>
          <BaseButton variant="ghost" @click="app.go('drill')">调整设置</BaseButton>
          <BaseButton variant="ghost" @click="review.openReview()">看错题本</BaseButton>
        </div>
      </CardPanel>

      <CardPanel v-if="drill.uniqueWrong.length">
        <div :class="cardLabel">没认出来的 · {{ drill.uniqueWrong.length }} 格</div>
        <div
          v-for="(cell, i) in drill.uniqueWrong"
          :key="i"
          class="mb-2.5 rounded-xl border border-line bg-white px-4 py-3.5 last:mb-0 max-[620px]:px-[13px] max-[620px]:py-3"
        >
          <div class="text-[14px] font-semibold">
            {{ cell.label }}
            <TagPill class="ml-2">{{ cell.formula }}</TagPill>
          </div>
          <div v-if="drill.exampleOf(cell)" class="mt-1 text-[13.5px] leading-[1.5] text-muted">
            {{ drill.exampleOf(cell)?.zh }}<br />{{ drill.exampleOf(cell)?.en }}
          </div>
        </div>
      </CardPanel>

      <CardPanel v-else>
        <div :class="cardLabel">全对</div>
        <div class="text-[14px] text-muted">12 格都认得，可以回到造句页去用它们了。</div>
      </CardPanel>
    </div>
  </ScreenShell>
</template>
