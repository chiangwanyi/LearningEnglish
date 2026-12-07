<script setup lang="ts">
import { computed } from 'vue'

type Variant = 'primary' | 'neutral' | 'alt'

const props = withDefaults(defineProps<{ variant?: Variant }>(), { variant: 'primary' })

const variants: Record<Variant, string> = {
  primary: 'bg-primary-soft text-primary-deep font-semibold',
  neutral: 'bg-[#F1F2F7] text-[#5A6072] font-medium',
  alt: 'bg-[#FFF6E5] text-[#8A5A00] font-medium',
}

const classes = computed(() => variants[props.variant])
</script>

<template>
  <span :class="['inline-block rounded-[6px] px-[9px] py-0.5 text-[11px] tracking-normal normal-case', classes]">
    <slot />
  </span>
</template>
