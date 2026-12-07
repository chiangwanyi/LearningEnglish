<script setup lang="ts">
withDefaults(
  defineProps<{
    /** 页面标识，同时作为测试锚点 data-screen */
    screen: string
    /** 底部有吸底操作条时，给内容底部留出空间，避免按钮盖住最后一行 */
    hasBar?: boolean
  }>(),
  { hasBar: false },
)
</script>

<template>
  <div
    :data-screen="screen"
    class="mx-auto w-full max-w-[820px] px-[18px] pt-7 pb-14 max-[620px]:px-3.5 max-[620px]:pt-[calc(16px+env(safe-area-inset-top))] max-[620px]:pb-[calc(28px+env(safe-area-inset-bottom))]"
    :class="hasBar && 'max-[620px]:pb-[calc(104px+env(safe-area-inset-bottom))]'"
  >
    <slot />
  </div>
</template>
