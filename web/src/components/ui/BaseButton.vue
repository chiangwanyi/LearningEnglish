<script setup lang="ts">
import { computed } from 'vue'

type Variant = 'primary' | 'ghost' | 'mini'

const props = withDefaults(
  defineProps<{
    variant?: Variant
    disabled?: boolean
    type?: 'button' | 'submit'
  }>(),
  { variant: 'primary', disabled: false, type: 'button' },
)

const variants: Record<Variant, string> = {
  primary:
    'inline-flex min-h-0 items-center justify-center rounded-[11px] bg-primary px-[26px] py-[11px] text-[15px] font-semibold tracking-[.3px] text-white transition hover:bg-primary-deep active:scale-[.98] disabled:cursor-not-allowed disabled:bg-[#C9CCDD] max-[620px]:min-h-[46px] max-[620px]:py-0',
  ghost:
    'inline-flex min-h-0 items-center justify-center rounded-[11px] border-[1.5px] border-line bg-transparent px-5 py-[11px] text-[14px] font-medium text-muted transition hover:border-[#C9CCDD] hover:bg-white hover:text-ink disabled:cursor-not-allowed disabled:opacity-40 max-[620px]:min-h-[46px] max-[620px]:py-0',
  mini: 'inline-flex items-center bg-transparent px-0.5 text-[12.5px] font-medium text-primary underline underline-offset-[3px] transition hover:text-primary-deep',
}

const classes = computed(() => variants[props.variant])
</script>

<template>
  <button :type="type" :disabled="disabled" :class="classes">
    <slot />
  </button>
</template>
