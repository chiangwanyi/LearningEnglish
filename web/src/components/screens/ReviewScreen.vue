<script setup lang="ts">
import { computed } from 'vue'
import ScreenShell from '@/components/ui/ScreenShell.vue'
import CardPanel from '@/components/ui/CardPanel.vue'
import TabsNav from '@/components/ui/TabsNav.vue'
import HeroBlock from '@/components/ui/HeroBlock.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import TagPill from '@/components/ui/TagPill.vue'
import { accuracyColor, fmtTime } from '@/lib/format'
import { useAppStore } from '@/stores/app'
import { useReviewStore } from '@/stores/review'

const app = useAppStore()
const review = useReviewStore()

const cardLabel =
  'mb-3 flex flex-wrap items-center gap-2 text-[11px] font-semibold uppercase tracking-[1.2px] text-muted max-[620px]:mb-2.5'
const emptyText = 'text-[13.5px] leading-[1.75] text-muted'
const noteLine = 'mt-2.5 text-[12px] leading-[1.7] text-muted'
const monoText = 'font-mono'

const days = computed(() => review.overview?.by_day ?? [])

function onTab(tab: 'sentence' | 'drill' | 'review'): void {
  if (tab === 'sentence') app.go('setup')
  else if (tab === 'drill') app.go('drill')
}
</script>

<template>
  <ScreenShell screen="review">
    <TabsNav active="review" @select="onTab" />

    <HeroBlock title="练过的都在这">
      后端存的是每次作答的原始明细，不是一句「正确率 80%」。哪句话拼不出来、错了几次，往下翻。
    </HeroBlock>

    <div class="flex flex-col gap-4 max-[620px]:gap-3">
      <CardPanel v-if="!review.online">
        <div :class="cardLabel">
          后端未连接
          <TagPill variant="neutral">{{ review.outboxCount }} 轮待上传</TagPill>
        </div>
        <div :class="emptyText">
          练习照做，记录先存在这台机器的浏览器里，后端一起来就自动补传。 默认地址
          <span :class="monoText">{{ review.defaultApi }}</span
          >。
        </div>
        <div class="mt-2.5 flex flex-wrap gap-2">
          <input
            v-model="review.apiInput"
            class="min-w-0 flex-[1_1_220px] rounded-[10px] border-[1.5px] border-line bg-white px-3 py-[9px] font-mono text-[12.5px] text-ink focus:border-primary focus:outline-none"
            placeholder="http://127.0.0.1:8787"
            @keyup.enter="review.applyApi()"
          />
          <BaseButton variant="ghost" @click="review.applyApi()">保存并连接</BaseButton>
          <BaseButton variant="ghost" @click="review.checkApi(false)">重试</BaseButton>
        </div>
        <div :class="noteLine">
          启动：在 <span :class="monoText">backend/</span> 目录执行
          <span :class="monoText">go run ./cmd/server</span>
        </div>
      </CardPanel>

      <CardPanel v-if="review.overview">
        <div :class="cardLabel">
          <span
            class="mr-1.5 inline-block size-[7px] rounded-full"
            :class="review.online ? 'bg-ok-line shadow-[0_0_0_3px_rgba(134,217,166,.28)]' : 'bg-[#C9CCDD]'"
          />
          总览
          <TagPill variant="neutral">
            {{ review.overview.sessions }} 轮 · {{ review.overview.questions }} 题
          </TagPill>
        </div>

        <div class="grid grid-cols-4 gap-2.5 max-[620px]:grid-cols-2 max-[620px]:gap-2">
          <div class="rounded-xl border border-line bg-[#FBFBFE] px-3 pt-3 pb-[11px] max-[620px]:px-[11px] max-[620px]:py-2.5">
            <div class="text-[26px] font-bold leading-[1.1] tracking-[-1px] max-[620px]:text-[23px]">
              {{ review.overview.accuracy }}<small class="ml-0.5 text-[12px] font-medium tracking-normal text-muted">%</small>
            </div>
            <div class="mt-[5px] text-[11.5px] text-muted">总正确率</div>
          </div>
          <div class="rounded-xl border border-line bg-[#FBFBFE] px-3 pt-3 pb-[11px] max-[620px]:px-[11px] max-[620px]:py-2.5">
            <div class="text-[26px] font-bold leading-[1.1] tracking-[-1px] max-[620px]:text-[23px]">
              {{ review.overview.streak_days }}<small class="ml-0.5 text-[12px] font-medium tracking-normal text-muted">天</small>
            </div>
            <div class="mt-[5px] text-[11.5px] text-muted">连续练习</div>
          </div>
          <div class="rounded-xl border border-line bg-[#FBFBFE] px-3 pt-3 pb-[11px] max-[620px]:px-[11px] max-[620px]:py-2.5">
            <div class="text-[26px] font-bold leading-[1.1] tracking-[-1px] max-[620px]:text-[23px]">
              {{ review.overview.today_questions }}
            </div>
            <div class="mt-[5px] text-[11.5px] text-muted">今日题量</div>
          </div>
          <div class="rounded-xl border border-line bg-[#FBFBFE] px-3 pt-3 pb-[11px] max-[620px]:px-[11px] max-[620px]:py-2.5">
            <div
              class="text-[26px] font-bold leading-[1.1] tracking-[-1px] max-[620px]:text-[23px]"
              :class="review.overview.wrong_open > 0 && 'text-bad'"
            >
              {{ review.overview.wrong_open }}
            </div>
            <div class="mt-[5px] text-[11.5px] text-muted">待攻克错题</div>
          </div>
        </div>

        <div v-if="days.length" class="mt-[18px] flex h-[74px] items-end gap-1 max-[620px]:mt-3.5 max-[620px]:h-[62px] max-[620px]:gap-[3px]">
          <div
            v-for="(day, i) in days"
            :key="day.date"
            class="flex min-w-0 flex-1 flex-col items-center justify-end gap-1"
            :title="day.date + '：' + day.questions + ' 题' + (day.questions ? '，正确率 ' + day.accuracy + '%' : '')"
          >
            <div
              class="w-full min-h-[2px] rounded-t-[4px] rounded-b-[2px] transition-[height] duration-300"
              :class="
                day.questions > 0
                  ? i === days.length - 1
                    ? 'bg-primary-deep'
                    : 'bg-primary'
                  : 'bg-transparent'
              "
              :style="{ height: review.barHeight(day) + 'px' }"
            />
            <div class="whitespace-nowrap text-[9px] text-[#AEB3C2] max-[620px]:text-[8px]">
              {{ i % 3 === 0 || i === days.length - 1 ? day.date.slice(5) : '' }}
            </div>
          </div>
        </div>
        <div v-if="review.cacheAt && !review.online" :class="noteLine">
          离线缓存 · 更新于 {{ review.cacheAt }}
        </div>
      </CardPanel>

      <CardPanel v-if="review.online || review.wrongs.length">
        <div :class="cardLabel">
          错题本
          <TagPill variant="neutral">{{ review.wrongs.length }} 条</TagPill>
          <BaseButton
            v-if="review.wrongs.length"
            variant="mini"
            class="ml-auto"
            @click="review.practiceAllWrong()"
          >
            全部重练
          </BaseButton>
        </div>

        <div
          v-for="w in review.wrongs"
          :key="w.kind + ':' + w.key"
          class="flex gap-3 border-b border-dashed border-line py-[13px] last:border-b-0 last:pb-0 max-[620px]:flex-col max-[620px]:gap-2.5"
        >
          <div class="min-w-0 flex-1">
            <div class="text-[14px] font-semibold leading-[1.5] break-words">{{ w.zh || w.key }}</div>
            <div v-if="w.en" class="mt-[3px] text-[13px] leading-[1.5] break-words text-muted">{{ w.en }}</div>
            <div class="mt-[7px] flex flex-wrap items-center gap-[7px]">
              <span class="rounded-[6px] bg-bad-soft px-2 py-0.5 text-[11.5px] text-bad">错 {{ w.wrong_count }} 次</span>
              <span v-if="w.correct_streak" class="rounded-[6px] bg-ok-soft px-2 py-0.5 text-[11.5px] text-ok">
                连对 {{ w.correct_streak }}
              </span>
            </div>
          </div>
          <div class="flex shrink-0 flex-col items-end justify-center gap-[7px] max-[620px]:flex-row max-[620px]:justify-start max-[620px]:gap-4">
            <BaseButton variant="mini" @click="review.practiceWrong(w)">重练</BaseButton>
            <BaseButton variant="mini" @click="review.markMastered(w)">已掌握</BaseButton>
          </div>
        </div>

        <div v-if="!review.wrongs.length" :class="emptyText">
          错题本是空的。要么确实都懂了，要么还没开始练——
          <BaseButton variant="mini" @click="app.go('setup')">去做一轮</BaseButton>
        </div>
      </CardPanel>

      <CardPanel v-if="review.history.length">
        <div :class="cardLabel">
          最近练习<span class="ml-1 text-[11px] font-normal normal-case tracking-normal text-[#AEB3C2]">
            近 {{ review.history.length }} 轮
          </span>
        </div>
        <div
          v-for="s in review.history"
          :key="s.id"
          class="grid grid-cols-[46px_minmax(0,1fr)_62px_54px] items-center gap-2 border-b border-dashed border-line py-[7px] text-[13px] last:border-b-0 max-[620px]:grid-cols-[42px_minmax(0,1fr)_58px_48px] max-[620px]:gap-1.5 max-[620px]:text-[12.5px]"
        >
          <span class="text-[11px] text-muted">{{ s.mode === 'drill' ? '结构' : '造句' }}</span>
          <span class="text-[12.5px] text-muted">
            {{ fmtTime(s.finished_at) }}<template v-if="!s.completed"> · 中断</template>
          </span>
          <span class="text-right text-muted">{{ s.correct }}/{{ s.total }}</span>
          <span class="text-right font-semibold" :style="{ color: accuracyColor(s.accuracy) }">{{ s.accuracy }}%</span>
        </div>
      </CardPanel>

      <CardPanel v-if="review.online && !review.overview">
        <div :class="emptyText">
          正在读取记录… 练一轮回来这里就有数据。
        </div>
      </CardPanel>
    </div>
  </ScreenShell>
</template>
