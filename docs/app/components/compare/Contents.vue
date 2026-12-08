<script setup lang="ts">
const props = defineProps<{
  links: { id: string; text: string }[];
}>();

const active = ref<string>();
let frame = 0;

function update() {
  frame = 0;
  const line = window.innerHeight * 0.3;
  const atBottom = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2;
  let current: string | undefined;
  for (const link of props.links) {
    const element = document.getElementById(link.id);
    if (element && element.getBoundingClientRect().top <= line) current = link.id;
  }
  if (atBottom && props.links.length) current = props.links[props.links.length - 1]!.id;
  active.value = current;
}

function schedule() {
  if (!frame) frame = requestAnimationFrame(update);
}

onMounted(() => {
  window.addEventListener('scroll', schedule, { passive: true });
  window.addEventListener('resize', schedule, { passive: true });
  update();
});

onBeforeUnmount(() => {
  window.removeEventListener('scroll', schedule);
  window.removeEventListener('resize', schedule);
  cancelAnimationFrame(frame);
});

watch(() => props.links, () => nextTick(update));
</script>

<template>
  <nav aria-label="On this page" class="text-[15.5px]/[1.4]">
    <b class="mb-1.5 block font-semibold text-neutral-900 dark:text-neutral-100">On this page</b>
    <ol class="border-b border-default">
      <li v-for="link in links" :key="link.id">
        <a
          :href="`#${link.id}`"
          :aria-current="active === link.id ? 'location' : undefined"
          class="relative block border-t border-default py-2.5 pl-3.5 transition-colors"
          :class="active === link.id ? 'text-neutral-900 dark:text-neutral-100' : 'text-neutral-600 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-neutral-100'"
        >
          <span v-if="active === link.id" class="absolute inset-y-2.5 left-0 w-0.5 rounded-full bg-[oklch(0.55_0.15_300)] dark:bg-[oklch(0.76_0.13_300)]" aria-hidden="true" />
          {{ link.text }}
        </a>
      </li>
    </ol>
  </nav>
</template>
