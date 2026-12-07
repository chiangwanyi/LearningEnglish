<script setup lang="ts">
import { ASPECTS, TIMES, cellCount, cellKey, cellNote, formula } from '@/lib/bank'

const props = withDefaults(
  defineProps<{
    /** select = 设置页可选格；study = 速查表，只读 */
    mode?: 'select' | 'study'
    /** select 模式下已选中的格子 key */
    selected?: string[]
  }>(),
  { mode: 'select', selected: () => [] },
)

const emit = defineEmits<{ toggle: [time: string, aspect: string] }>()

const isOn = (time: string, aspect: string): boolean =>
  props.mode === 'select' && props.selected.includes(cellKey(time, aspect))

function onClick(time: string, aspect: string): void {
  if (props.mode === 'select') emit('toggle', time, aspect)
}
</script>

<template>
  <div
    class="grid grid-cols-[62px_repeat(4,minmax(0,1fr))] gap-2 max-[620px]:grid-cols-[40px_repeat(4,minmax(0,1fr))] max-[620px]:gap-[5px] max-[400px]:grid-cols-[32px_repeat(4,minmax(0,1fr))] max-[400px]:gap-1"
  >
    <div />
    <div
      v-for="aspect in ASPECTS"
      :key="'h-' + aspect.key"
      class="px-0.5 pb-0.5 text-center text-[11.5px] font-medium text-muted max-[620px]:text-[10.5px] max-[400px]:text-[9.5px]"
    >
      {{ aspect.zh }}
    </div>

    <template v-for="time in TIMES" :key="'r-' + time.key">
      <div
        class="flex items-center justify-center text-[12.5px] font-semibold whitespace-nowrap text-ink max-[620px]:text-[11.5px]"
      >
        {{ time.zh }}
      </div>
      <button
        v-for="aspect in ASPECTS"
        :key="'c-' + time.key + aspect.key"
        type="button"
        data-role="cell"
        :data-key="cellKey(time.key, aspect.key)"
        :title="cellNote(time.key, aspect.key)"
        class="flex min-h-[58px] flex-col items-center justify-center gap-[3px] rounded-[10px] border-[1.5px] bg-white px-[5px] py-[9px] transition-[border-color,background] duration-150 max-[620px]:min-h-[54px] max-[620px]:px-1 max-[620px]:py-2 max-[400px]:min-h-[52px] max-[400px]:px-[3px] max-[400px]:py-[7px]"
        :class="[
          isOn(time.key, aspect.key) ? 'border-primary bg-primary-soft' : 'border-line',
          mode === 'select'
            ? isOn(time.key, aspect.key)
              ? 'cursor-pointer hover:border-primary-deep'
              : 'cursor-pointer hover:border-[#C9CCDD]'
            : 'cursor-default',
        ]"
        @click="onClick(time.key, aspect.key)"
      >
        <span
          class="text-center text-[11.5px] leading-[1.25] font-medium break-words max-[620px]:text-[10.5px] max-[400px]:text-[9.5px] max-[400px]:leading-[1.2]"
          :class="isOn(time.key, aspect.key) ? 'font-semibold text-primary-deep' : 'text-ink'"
        >
          {{ formula(time.key, aspect.key) }}
        </span>
        <span
          v-if="mode === 'select'"
          class="text-[11px] max-[620px]:text-[10px]"
          :class="isOn(time.key, aspect.key) ? 'text-[#8A8FD8]' : 'text-[#AEB3C2]'"
        >
          {{ cellCount(time.key, aspect.key) }} 句
        </span>
      </button>
    </template>
  </div>
</template>
