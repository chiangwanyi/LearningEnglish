<script setup lang="ts">
type TabKey = 'sentence' | 'drill' | 'review'

const props = defineProps<{ active: TabKey }>()
const emit = defineEmits<{ select: [tab: TabKey] }>()

const tabs: { v: TabKey; l: string }[] = [
  { v: 'sentence', l: '造句训练' },
  { v: 'drill', l: '结构训练' },
  { v: 'review', l: '回顾' },
]

function onClick(tab: TabKey): void {
  if (tab !== props.active) emit('select', tab)
}
</script>

<template>
  <div class="mb-5 inline-flex gap-1 rounded-xl bg-[#E9EBF4] p-1 max-[620px]:mb-4 max-[620px]:w-full">
    <button
      v-for="tab in tabs"
      :key="tab.v"
      type="button"
      class="rounded-[9px] px-5 py-2 text-[13.5px] font-semibold text-muted transition hover:text-ink max-[620px]:flex-1 max-[620px]:px-2 max-[620px]:py-[11px] max-[620px]:text-[13px]"
      :class="active === tab.v && 'bg-white text-primary-deep shadow-[0_1px_3px_rgba(20,24,40,.1)]'"
      @click="onClick(tab.v)"
    >
      {{ tab.l }}
    </button>
  </div>
</template>
