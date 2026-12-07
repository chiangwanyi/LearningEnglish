<script setup lang="ts">
export interface SegmentOption {
  v: string
  l: string
}

withDefaults(
  defineProps<{
    modelValue: string
    options: SegmentOption[]
    /** 手机上排两列等宽（选项多、文字长时用） */
    grid2?: boolean
  }>(),
  { grid2: false },
)

defineEmits<{ 'update:modelValue': [value: string] }>()
</script>

<template>
  <div
    class="flex flex-wrap gap-2"
    :class="grid2 && 'max-[620px]:grid max-[620px]:grid-cols-2 max-[620px]:gap-2'"
  >
    <button
      v-for="opt in options"
      :key="opt.v"
      type="button"
      class="rounded-[10px] border-[1.5px] bg-white px-[18px] py-[9px] text-[14px] font-medium text-muted transition hover:border-[#C9CCDD] hover:text-ink max-[620px]:inline-flex max-[620px]:min-h-[44px] max-[620px]:items-center max-[620px]:justify-center max-[620px]:px-[15px] max-[620px]:py-[11px] max-[400px]:px-3 max-[400px]:py-2.5 max-[400px]:text-[13px]"
      :class="
        modelValue === opt.v
          ? 'border-primary bg-primary-soft font-semibold text-primary-deep'
          : 'border-line'
      "
      @click="$emit('update:modelValue', opt.v)"
    >
      {{ opt.l }}
    </button>
  </div>
</template>
