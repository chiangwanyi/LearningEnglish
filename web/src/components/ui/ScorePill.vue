<script setup lang="ts">
defineProps<{ correct: number; wrong: number }>()
</script>

<template>
  <div
    class="flex items-center gap-3.5 rounded-full border border-line bg-card px-4 py-[7px] text-[13px] text-muted shadow-[0_1px_2px_rgba(20,24,40,.04)] max-[620px]:gap-2.5 max-[620px]:px-3 max-[620px]:py-1.5 max-[620px]:text-[12px] max-[400px]:px-2.5 max-[400px]:py-[5px] max-[400px]:text-[11.5px]"
  >
    <span>正确 <b class="text-[14px] font-semibold text-ink max-[620px]:text-[13px]">{{ correct }}</b></span>
    <span class="size-1 rounded-full bg-line" />
    <span>错误 <b class="text-[14px] font-semibold text-ink max-[620px]:text-[13px]">{{ wrong }}</b></span>
  </div>
</template>
