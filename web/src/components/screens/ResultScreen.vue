<script setup lang="ts">
import ScreenShell from '@/components/ui/ScreenShell.vue'
import CardPanel from '@/components/ui/CardPanel.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import TagPill from '@/components/ui/TagPill.vue'
import { useReviewStore } from '@/stores/review'
import { useSentenceStore } from '@/stores/sentence'

const sentence = useSentenceStore()
const review = useReviewStore()

const cardLabel =
  'mb-3 flex flex-wrap items-center gap-2 text-[11px] font-semibold uppercase tracking-[1.2px] text-muted max-[620px]:mb-2.5'
</script>

<template>
  <ScreenShell screen="result">
    <div class="flex flex-col gap-4 max-[620px]:gap-3">
      <CardPanel>
        <div class="mb-1.5 flex items-baseline gap-2.5">
          <span
            class="text-[56px] font-bold leading-none tracking-[-2px] max-[620px]:text-[48px]"
            :style="{ color: sentence.scoreColor }"
          >
            {{ sentence.accuracy }}
          </span>
          <span class="text-[20px] font-medium text-muted">% 正确率</span>
        </div>
        <div class="text-[14px] text-muted">
          答对 {{ sentence.stats.correct }} 题，答错 {{ sentence.stats.wrong }} 题，共
          {{ sentence.queue.length }} 题。
        </div>
        <div class="mt-[18px] flex flex-wrap items-center gap-2.5">
          <BaseButton @click="sentence.start()">再练一轮</BaseButton>
          <BaseButton variant="ghost" @click="sentence.backToSetup()">调整设置</BaseButton>
          <BaseButton variant="ghost" @click="review.openReview()">看错题本</BaseButton>
        </div>
      </CardPanel>

      <CardPanel v-if="sentence.wrongList.length">
        <div :class="cardLabel">错题回顾 · {{ sentence.wrongList.length }} 句</div>
        <div
          v-for="(w, i) in sentence.wrongList"
          :key="i"
          class="mb-2.5 rounded-xl border border-line bg-white px-4 py-3.5 last:mb-0 max-[620px]:px-[13px] max-[620px]:py-3"
        >
          <div class="mb-[5px] text-[14px] font-semibold">{{ w.zh }}</div>
          <div class="text-[13.5px] leading-[1.5] text-muted">{{ w.en }}</div>
          <div v-if="w.tags.length" class="mt-[7px] flex flex-wrap gap-1.5">
            <TagPill v-for="tag in w.tags" :key="tag" variant="alt">{{ tag }}</TagPill>
          </div>
        </div>
      </CardPanel>

      <CardPanel v-else>
        <div :class="cardLabel">全部正确</div>
        <div class="text-[14px] text-muted">这一轮没有错题，可以把干扰词调高再试。</div>
      </CardPanel>
    </div>
  </ScreenShell>
</template>
