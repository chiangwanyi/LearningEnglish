<script setup lang="ts">
import { computed } from 'vue'

type State = 'default' | 'used' | 'picked'

const props = withDefaults(
  defineProps<{
    /** 词块状态：普通词库 / 已用掉 / 已放进答案 */
    state?: State
    /** 判完之后锁住，不能再改 */
    locked?: boolean
  }>(),
  { state: 'default', locked: false },
)

const base =
  'inline-flex items-center rounded-[11px] border-[1.5px] px-[15px] py-2 text-[15px] font-medium leading-[1.3] whitespace-nowrap shadow-[0_1px_2px_rgba(20,24,40,.05)] transition-[transform,border-color,box-shadow,background] duration-100 select-none max-[620px]:rounded-[10px] max-[620px]:px-[15px] max-[620px]:py-[11px] max-[400px]:px-3 max-[400px]:py-2.5 max-[400px]:text-[14.5px]'

const states: Record<State, string> = {
  default:
    'cursor-pointer border-[#DDE0EC] bg-white text-ink hover:-translate-y-0.5 hover:border-[#B9BED6] hover:shadow-[0_4px_10px_rgba(20,24,40,.09)] active:translate-y-0 active:scale-[.97]',
  picked:
    'cursor-pointer border-[#C7CBF5] bg-primary-soft text-primary-deep shadow-[0_1px_2px_rgba(79,70,229,.12)] hover:border-[#A9AFF0]',
  used: 'pointer-events-none border-dashed border-[#DDE0EC] bg-[#FAFAFD] text-ink opacity-30 shadow-none',
}

const classes = computed(() => [base, states[props.state], props.locked && 'pointer-events-none'])
</script>

<template>
  <button type="button" data-role="tile" :class="classes" :disabled="state === 'used'">
    <slot />
  </button>
</template>
