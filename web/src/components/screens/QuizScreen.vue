<script setup lang="ts">
import { computed } from 'vue'
import ScreenShell from '@/components/ui/ScreenShell.vue'
import CardPanel from '@/components/ui/CardPanel.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import WordTile from '@/components/ui/WordTile.vue'
import TagPill from '@/components/ui/TagPill.vue'
import ScorePill from '@/components/ui/ScorePill.vue'
import ProgressTrack from '@/components/ui/ProgressTrack.vue'
import FeedbackBox from '@/components/ui/FeedbackBox.vue'
import { topicTags } from '@/lib/bank'
import { useSentenceStore } from '@/stores/sentence'

const sentence = useSentenceStore()

const zoneClass = computed(() => ({
  'border-ok-line bg-ok-soft animate-pop': sentence.status === 'correct',
  'border-bad-line bg-bad-soft animate-shake': sentence.status === 'wrong',
}))

const cardLabel =
  'mb-3 flex flex-wrap items-center gap-2 text-[11px] font-semibold uppercase tracking-[1.2px] text-muted max-[620px]:mb-2.5'
const metaNote = 'text-[11px] normal-case tracking-normal text-[#AEB3C2] font-normal'
const actionsBar =
  'mt-[18px] flex flex-wrap items-center gap-2.5 max-[620px]:fixed max-[620px]:inset-x-0 max-[620px]:bottom-0 max-[620px]:z-20 max-[620px]:m-0 max-[620px]:gap-2 max-[620px]:border-t max-[620px]:border-line max-[620px]:bg-white/97 max-[620px]:px-3.5 max-[620px]:pt-2.5 max-[620px]:pb-[calc(10px+env(safe-area-inset-bottom))] max-[620px]:shadow-[0_-2px_14px_rgba(20,24,40,.07)] max-[620px]:backdrop-blur-sm'
</script>

<template>
  <ScreenShell screen="quiz" has-bar>
    <div class="mb-[18px] flex items-center justify-between gap-4 max-[620px]:mb-3 max-[620px]:gap-2.5">
      <div class="text-[15px] font-semibold tracking-[.3px] text-primary-deep max-[620px]:text-[14px]">
        造句训练<span class="ml-2 text-[13px] font-normal text-muted max-[620px]:ml-1.5 max-[620px]:text-[12px]">
          {{ sentence.idx + 1 }} / {{ sentence.queue.length }}
        </span>
      </div>
      <ScorePill :correct="sentence.stats.correct" :wrong="sentence.stats.wrong" />
    </div>

    <ProgressTrack :value="sentence.progressPct" />

    <div v-if="sentence.q" class="flex flex-col gap-4 max-[620px]:gap-3">
      <CardPanel>
        <div :class="cardLabel">中文</div>
        <p class="m-0 text-[clamp(19px,2.6vw,25px)] font-semibold leading-[1.65] tracking-[.2px] text-ink">
          {{ sentence.q.item.zh }}
        </p>
      </CardPanel>

      <CardPanel>
        <div :class="cardLabel">
          你的翻译
          <span :class="metaNote">
            {{ sentence.picked.length }} / {{ sentence.q.answer.length }} 词
          </span>
        </div>

        <div
          data-role="answer-zone"
          class="flex min-h-[78px] flex-wrap content-start gap-2 rounded-xl border-[1.5px] border-dashed border-line bg-[#FBFBFE] p-3 transition-[border-color,background] duration-200 max-[620px]:min-h-[70px] max-[620px]:gap-[7px] max-[620px]:p-2.5"
          :class="zoneClass"
        >
          <span
            v-if="sentence.picked.length === 0"
            class="bg-transparent pl-1.5 text-[14px] leading-[52px] text-[#AEB3C2] max-[620px]:leading-[46px]"
          >
            点击下方的词块，按英文顺序放进来
          </span>
          <WordTile
            v-for="(tile, i) in sentence.picked"
            :key="tile.id"
            state="picked"
            :locked="sentence.status !== 'answering'"
            @click="sentence.unpick(i)"
          >
            {{ tile.text }}
          </WordTile>
        </div>

        <FeedbackBox v-if="sentence.status === 'correct'" tone="ok">
          完全正确<span class="mt-1 block font-semibold break-words text-ink">{{ sentence.q.item.en }}</span>
          <span
            v-if="topicTags(sentence.q.item).length"
            data-role="tag-list"
            class="mt-2 flex flex-wrap items-center gap-1.5"
          >
            <TagPill v-for="tag in topicTags(sentence.q.item)" :key="tag" variant="alt">{{ tag }}</TagPill>
          </span>
        </FeedbackBox>
        <FeedbackBox v-else-if="sentence.status === 'wrong'" tone="bad">
          顺序或选词有误。正确答案是：<span class="mt-1 block font-semibold break-words text-ink">{{ sentence.q.item.en }}</span>
          <span
            v-if="topicTags(sentence.q.item).length"
            data-role="tag-list"
            class="mt-2 flex flex-wrap items-center gap-1.5"
          >
            <TagPill v-for="tag in topicTags(sentence.q.item)" :key="tag" variant="alt">{{ tag }}</TagPill>
          </span>
        </FeedbackBox>

        <div :class="actionsBar">
          <template v-if="sentence.status === 'answering'">
            <BaseButton
              data-role="check"
              class="max-[620px]:flex-1"
              :disabled="sentence.picked.length === 0"
              @click="sentence.check()"
            >
              检查
            </BaseButton>
            <BaseButton
              data-role="clear"
              variant="ghost"
              :disabled="sentence.picked.length === 0"
              @click="sentence.clearAnswer()"
            >
              清空
            </BaseButton>
            <BaseButton data-role="hint" variant="ghost" @click="sentence.hint()">提示首词</BaseButton>
          </template>
          <template v-else>
            <BaseButton data-role="next" class="max-[620px]:flex-1" @click="sentence.next()">
              {{ sentence.isLast ? '查看结果' : '下一题' }}
            </BaseButton>
            <BaseButton
              v-if="sentence.status === 'wrong'"
              data-role="retry"
              variant="ghost"
              @click="sentence.retry()"
            >
              再试一次
            </BaseButton>
          </template>
        </div>
      </CardPanel>

      <CardPanel>
        <div :class="cardLabel">
          词库
          <span :class="metaNote">
            共 {{ sentence.q.tiles.length }} 块 · 统一小写，缩写已展开
          </span>
        </div>
        <div data-role="word-pool" class="flex min-h-14 flex-wrap gap-[9px] max-[620px]:gap-2">
          <WordTile
            v-for="tile in sentence.q.tiles"
            :key="tile.id"
            :state="sentence.isUsed(tile.id) ? 'used' : 'default'"
            :locked="sentence.status !== 'answering'"
            @click="sentence.pick(tile)"
          >
            {{ tile.text }}
          </WordTile>
        </div>
      </CardPanel>
    </div>
  </ScreenShell>
</template>
