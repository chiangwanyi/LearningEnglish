<script setup lang="ts">
import ScreenShell from '@/components/ui/ScreenShell.vue'
import CardPanel from '@/components/ui/CardPanel.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import TagPill from '@/components/ui/TagPill.vue'
import ScorePill from '@/components/ui/ScorePill.vue'
import ProgressTrack from '@/components/ui/ProgressTrack.vue'
import FeedbackBox from '@/components/ui/FeedbackBox.vue'
import MiniMap from '@/components/ui/MiniMap.vue'
import { useDrillStore } from '@/stores/drill'
import type { CellInfo } from '@/types'

const drill = useDrillStore()

const optBase =
  'flex items-center gap-2.5 rounded-xl border-[1.5px] bg-white px-[15px] py-[13px] text-left text-[15px] font-semibold leading-[1.35] text-ink transition-[transform,border-color,box-shadow,background] duration-150 max-[620px]:min-h-[52px] max-[620px]:px-4 max-[620px]:py-[15px]'

function optClass(opt: CellInfo): string {
  const state = drill.optClass(opt)
  if (state === 'ok') return 'border-ok-line bg-ok-soft text-ok'
  if (state === 'bad') return 'border-bad-line bg-bad-soft text-bad'
  if (state === 'dim') return 'border-[#DDE0EC] opacity-[.42]'
  return 'border-[#DDE0EC] hover:-translate-y-px hover:border-[#B9BED6] hover:shadow-[0_3px_8px_rgba(20,24,40,.07)]'
}
</script>

<template>
  <ScreenShell screen="drill-quiz">
    <div class="mb-[18px] flex items-center justify-between gap-4 max-[620px]:mb-3 max-[620px]:gap-2.5">
      <div class="text-[15px] font-semibold tracking-[.3px] text-primary-deep max-[620px]:text-[14px]">
        结构训练<span class="ml-2 text-[13px] font-normal text-muted max-[620px]:ml-1.5 max-[620px]:text-[12px]">
          {{ drill.dIdx + 1 }} / {{ drill.dQueue.length }}
        </span>
      </div>
      <ScorePill :correct="drill.dStats.correct" :wrong="drill.dStats.wrong" />
    </div>

    <ProgressTrack :value="drill.drillProgress" />

    <CardPanel v-if="drill.dCur">
      <div
        class="mb-3 flex flex-wrap items-center gap-2 text-[11px] font-semibold uppercase tracking-[1.2px] text-muted max-[620px]:mb-2.5"
      >
        {{ drill.dCur.dir === 'zh2en' ? '看名字 · 选结构' : '看结构 · 选名字' }}
        <TagPill variant="neutral">{{ drill.dCur.dir === 'zh2en' ? '中文 → 英文' : '英文 → 中文' }}</TagPill>
      </div>

      <div
        v-if="drill.dCur.dir === 'zh2en'"
        class="flex flex-wrap items-baseline gap-3 rounded-xl border border-line bg-[#F7F8FC] px-5 py-4 text-[clamp(21px,3.2vw,28px)] font-bold leading-[1.45] tracking-[.3px] max-[620px]:px-4 max-[620px]:py-3.5 max-[400px]:text-[19px]"
      >
        <span>{{ drill.timeZh(drill.dCur.cell.t) }}</span>
        <span class="font-normal text-[#C3C7D8]">·</span>
        <span>{{ drill.aspectZh(drill.dCur.cell.a) }}</span>
      </div>
      <div
        v-else
        class="flex flex-wrap items-baseline gap-3 rounded-xl border border-line bg-[#F7F8FC] px-5 py-4 text-[clamp(21px,3.2vw,28px)] font-bold leading-[1.45] max-[620px]:px-4 max-[620px]:py-3.5"
      >
        <span class="font-mono tracking-normal">{{ drill.dCur.cell.formula }}</span>
      </div>

      <div class="mt-4 grid grid-cols-2 gap-2.5 max-[620px]:grid-cols-1 max-[620px]:gap-[9px]">
        <button
          v-for="opt in drill.dCur.opts"
          :key="opt.key"
          type="button"
          data-role="opt"
          :data-key="opt.key"
          :class="[optBase, optClass(opt), drill.dCur.dir === 'zh2en' && 'font-mono text-[14px]']"
          :disabled="drill.dDone"
          @click="drill.drillChoose(opt)"
        >
          <span>{{ drill.optText(opt, drill.dCur.dir) }}</span>
        </button>
      </div>

      <FeedbackBox v-if="drill.dDone && drill.dChosen === drill.dCur.answerKey" tone="ok">
        对。<span class="mt-1 block font-semibold text-ink">
          {{ drill.dCur.cell.label }} = {{ drill.dCur.cell.formula }}
        </span>
      </FeedbackBox>
      <FeedbackBox v-else-if="drill.dDone" tone="bad">
        {{ drill.dCur.cell.label }} 对应 <b>{{ drill.dCur.cell.formula }}</b>，你选的是
        <b>{{ drill.chosenText }}</b>。
      </FeedbackBox>

      <div v-if="drill.dDone" class="mt-4 border-t border-dashed border-line pt-3.5">
        <div class="mb-1.5 text-[11px] font-semibold uppercase tracking-[1.2px] text-muted">
          这个格子的例句
        </div>
        <template v-if="drill.exampleOf(drill.dCur.cell)">
          <div class="mb-0.5 text-[14px] font-semibold">{{ drill.exampleOf(drill.dCur.cell)?.zh }}</div>
          <div class="text-[13.5px] leading-[1.55] text-muted">{{ drill.exampleOf(drill.dCur.cell)?.en }}</div>
        </template>
        <MiniMap
          :answer-key="drill.dCur.answerKey"
          :chosen-key="drill.dChosen && drill.dChosen !== drill.dCur.answerKey ? drill.dChosen : null"
        />
      </div>

      <div v-if="drill.dDone" class="mt-[18px] flex flex-wrap items-center gap-2.5">
        <BaseButton data-role="drill-next" @click="drill.drillNext()">
          {{ drill.dIdx === drill.dQueue.length - 1 ? '查看结果' : '下一题' }}
        </BaseButton>
        <span class="hidden text-[12.5px] text-muted desktop:inline">按 Enter 继续</span>
      </div>
    </CardPanel>
  </ScreenShell>
</template>
