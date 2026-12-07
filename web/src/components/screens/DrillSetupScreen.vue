<script setup lang="ts">
import { computed } from 'vue'
import ScreenShell from '@/components/ui/ScreenShell.vue'
import CardPanel from '@/components/ui/CardPanel.vue'
import TabsNav from '@/components/ui/TabsNav.vue'
import HeroBlock from '@/components/ui/HeroBlock.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import SegmentedControl from '@/components/ui/SegmentedControl.vue'
import TimeAspectMatrix from '@/components/ui/TimeAspectMatrix.vue'
import { DRILL_DIRS, DRILL_SCOPES, useDrillStore } from '@/stores/drill'
import { useAppStore } from '@/stores/app'
import { useReviewStore } from '@/stores/review'
import type { DrillDirection, DrillScope } from '@/types'

const app = useAppStore()
const drill = useDrillStore()
const review = useReviewStore()

const dirOptions = DRILL_DIRS as { v: string; l: string }[]
const scopeOptions = DRILL_SCOPES as { v: string; l: string }[]

const dirValue = computed({
  get: () => drill.drillDir,
  set: (v: string) => {
    drill.drillDir = v as DrillDirection
  },
})
const scopeValue = computed({
  get: () => drill.drillScope,
  set: (v: string) => {
    drill.drillScope = v as DrillScope
  },
})
const countValue = computed({
  get: () => String(drill.drillCount),
  set: (v: string) => {
    drill.drillCount = Number(v)
  },
})

const countOptions = [12, 24, 36].map((n) => ({ v: String(n), l: `${n} 题` }))

const cardLabel =
  'mb-3 flex flex-wrap items-center gap-2 text-[11px] font-semibold uppercase tracking-[1.2px] text-muted max-[620px]:mb-2.5'
const fieldLabel = 'mb-2.5 flex flex-wrap items-baseline gap-2 text-[13px] font-semibold text-ink'
const fieldHint = 'text-[12px] font-normal text-muted'

function onTab(tab: 'sentence' | 'drill' | 'review'): void {
  if (tab === 'sentence') app.go('setup')
  else if (tab === 'review') review.openReview()
}
</script>

<template>
  <ScreenShell screen="drill">
    <TabsNav active="drill" @select="onTab" />

    <HeroBlock title="12 个格子，认得出吗">
      时间一点、体一点，两条线一交叉就锁定一个格子。这一页不造句，只练「名字 ↔ 结构」的双向指认。
    </HeroBlock>

    <div class="flex flex-col gap-4 max-[620px]:gap-3">
      <CardPanel>
        <div class="mb-[22px]">
          <div :class="fieldLabel">方向<span :class="fieldHint">两种方向的能力不是一回事</span></div>
          <SegmentedControl v-model="dirValue" :options="dirOptions" />
        </div>

        <div class="mb-[22px]">
          <div :class="fieldLabel">
            范围<span :class="fieldHint">{{ drill.drillCellCount }} 格</span>
          </div>
          <SegmentedControl v-model="scopeValue" :options="scopeOptions" grid2 />
        </div>

        <div class="mb-[22px]">
          <div :class="fieldLabel">
            题数<span :class="fieldHint">格子循环出题，不会有空格子</span>
          </div>
          <SegmentedControl v-model="countValue" :options="countOptions" />
        </div>

        <div class="mt-[18px] flex flex-wrap items-center gap-2.5">
          <BaseButton data-role="drill-start" @click="drill.drillStart()">开始训练</BaseButton>
          <span class="text-[13px] text-muted">覆盖 {{ drill.drillCellCount }} 个格子</span>
        </div>
      </CardPanel>

      <CardPanel>
        <div :class="cardLabel">
          全表速查
          <span class="text-[11px] font-normal normal-case tracking-normal text-[#AEB3C2]">
            位置就是名字，先记再练
          </span>
        </div>
        <TimeAspectMatrix mode="study" />
      </CardPanel>
    </div>
  </ScreenShell>
</template>
