<script setup lang="ts">
defineProps<{ title: string }>()
</script>

<template>
  <div class="px-1 pt-[26px] pb-[30px] max-[620px]:px-0.5 max-[620px]:pt-4 max-[620px]:pb-5">
    <h1
      class="m-0 mb-2.5 text-[clamp(24px,3.6vw,32px)] font-bold tracking-[-.3px] max-[620px]:mb-2 max-[620px]:text-[23px] max-[400px]:text-[21px]"
    >
      {{ title }}
    </h1>
    <p class="m-0 text-[14.5px] leading-[1.7] text-muted max-[620px]:text-[13.5px] max-[620px]:leading-[1.65]">
      <slot />
    </p>
  </div>
</template>
