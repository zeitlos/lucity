<script setup lang="ts">
import type { Comparison } from '~/utils/comparisons/types';

const props = defineProps<{
  take: NonNullable<Comparison['take']>;
}>();

const parts = computed(() => (typeof props.take === 'string' ? [props.take] : props.take));
</script>

<template>
  <figure class="flex flex-col gap-7 min-[90rem]:gap-5">
    <div class="relative -rotate-1 min-[90rem]:rotate-[1.5deg]">
      <div class="hot-take-shadow absolute top-2.5 -right-2.5 -bottom-2.5 left-2.5 rounded-2xl" aria-hidden="true" />
      <div class="relative rounded-2xl border-[1.5px] border-neutral-800 bg-neutral-50 px-6 py-5 dark:border-neutral-100 dark:bg-neutral-900">
        <div class="absolute -bottom-[9px] left-8 size-4 rotate-45 border-r-[1.5px] border-b-[1.5px] border-neutral-800 bg-neutral-50 min-[90rem]:-top-[9px] min-[90rem]:right-8 min-[90rem]:bottom-auto min-[90rem]:left-auto min-[90rem]:border-t-[1.5px] min-[90rem]:border-r-0 min-[90rem]:border-b-0 min-[90rem]:border-l-[1.5px] dark:border-neutral-100 dark:bg-neutral-900" aria-hidden="true" />
        <p class="flex items-center justify-between gap-3 font-display text-[22px]/tight text-neutral-900 italic dark:text-neutral-100">
          Christian's hot take
          <UIcon name="i-lucide-flame" class="size-5 shrink-0 text-orange-600 dark:text-orange-400" />
        </p>
        <blockquote class="mt-2.5 text-[17px]/relaxed text-neutral-700 dark:text-neutral-300">
          <template v-for="(part, index) in parts" :key="index">
            <template v-if="typeof part === 'string'">{{ part }}</template>
            <a v-else :href="part.href" target="_blank" rel="noopener" class="font-semibold text-neutral-900 underline decoration-1 underline-offset-4 dark:text-neutral-100">{{ part.text }}</a>
          </template>
        </blockquote>
      </div>
    </div>
    <figcaption class="flex items-center gap-3.5 px-1 min-[90rem]:order-first min-[90rem]:flex-row-reverse min-[90rem]:text-right">
      <img src="/img/founder-avatar.png" alt="" width="72" height="72" class="size-18 shrink-0 rounded-full">
      <span>
        <span class="block font-semibold text-neutral-900 dark:text-neutral-100">Christian Blättler</span>
        <span class="block text-[15px] text-neutral-600 dark:text-neutral-400">Cloud Architect, Creator of Lucity</span>
      </span>
    </figcaption>
  </figure>
</template>

<style scoped>
.hot-take-shadow {
  background-image: radial-gradient(circle at 1.25px 1.25px, oklch(0.25 0.04 55 / .62) 1.25px, transparent 0);
  background-size: 5px 5px;
}

.dark .hot-take-shadow {
  background-image: radial-gradient(circle at 1.25px 1.25px, oklch(1 0 0 / .42) 1.25px, transparent 0);
}
</style>
