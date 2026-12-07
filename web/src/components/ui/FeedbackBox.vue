<script setup lang="ts">
withDefaults(defineProps<{ tone?: 'ok' | 'bad' }>(), { tone: 'ok' })
</script>

<template>
  <div
    class="mt-4 flex items-start gap-3 rounded-xl px-4 py-3.5 text-[14px] leading-[1.6]"
    :class="
      tone === 'ok'
        ? 'border border-ok-line bg-ok-soft text-ok'
        : 'border border-bad-line bg-bad-soft text-bad'
    "
  >
    <span class="text-[15px] leading-[1.5] font-bold">{{ tone === 'ok' ? '✓' : '✗' }}</span>
    <div><slot /></div>
  </div>
</template>
