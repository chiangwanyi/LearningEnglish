<script setup lang="ts">
defineProps<{ value: number }>()
</script>

<template>
  <div class="mb-[22px] h-1.5 overflow-hidden rounded-full bg-[#E9EBF3] max-[620px]:mb-4">
    <div
      class="h-full rounded-full bg-primary transition-[width] duration-300 ease-out"
      :style="{ width: value + '%' }"
    />
  </div>
</template>
