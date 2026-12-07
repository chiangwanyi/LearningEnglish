<script setup lang="ts">
import { ASPECTS, TIMES, cellKey } from '@/lib/bank'

defineProps<{
  answerKey: string
  /** 用户选错的格子；没选错就传 null */
  chosenKey: string | null
}>()
</script>

<template>
  <div
    data-role="minimap"
    class="mt-4 grid grid-cols-[38px_repeat(4,minmax(0,1fr))] gap-1 max-[620px]:grid-cols-[34px_repeat(4,minmax(0,1fr))]"
  >
    <div />
    <div
      v-for="aspect in ASPECTS"
      :key="'h-' + aspect.key"
      class="pb-0.5 text-center text-[9.5px] text-[#AEB3C2]"
    >
      {{ aspect.zh.replace('体', '') }}
    </div>

    <template v-for="time in TIMES" :key="'r-' + time.key">
      <div class="flex items-center justify-center text-[10px] text-[#AEB3C2]">{{ time.zh }}</div>
      <div
        v-for="aspect in ASPECTS"
        :key="'c-' + time.key + aspect.key"
        class="h-[18px] rounded-[4px] max-[620px]:h-4"
        :class="
          cellKey(time.key, aspect.key) === answerKey
            ? 'bg-primary'
            : chosenKey && cellKey(time.key, aspect.key) === chosenKey
              ? 'bg-bad-line'
              : 'bg-[#F1F2F7]'
        "
      />
    </template>
  </div>
</template>
