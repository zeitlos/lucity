<script setup lang="ts">
const route = useRoute();

const markdownPath = computed(() => `/raw${route.path}.md`);
const copied = ref(false);

async function copyPage() {
  const markdown = await $fetch<string>(markdownPath.value, { responseType: 'text' });
  await navigator.clipboard.writeText(markdown);
  copied.value = true;
  setTimeout(() => {
    copied.value = false;
  }, 2000);
}
</script>

<template>
  <UFieldGroup size="sm">
    <UButton
      label="Copy page"
      :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
      color="neutral"
      variant="soft"
      :ui="{ leadingIcon: 'text-neutral size-3.5' }"
      @click="copyPage"
    />
    <UButton
      :to="markdownPath"
      target="_blank"
      external
      icon="i-simple-icons-markdown"
      color="neutral"
      variant="soft"
      aria-label="View as Markdown"
      class="border-l border-muted"
    />
  </UFieldGroup>
</template>
