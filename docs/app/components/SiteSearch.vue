<script setup lang="ts">
import type { ContentNavigationItem } from '@nuxt/content';

const { data: navigation } = await useAsyncData('search-navigation', () => queryCollectionNavigation('docs'), {
  transform: (items: ContentNavigationItem[]) => items.find(item => item.path === '/docs')?.children ?? items,
});

const { search, status, init } = useSearchCollection('docs', { immediate: false, ignoredTags: ['style'] });
const { open } = useContentSearch();

watch(open, (value) => {
  if (value && status.value === 'idle') {
    init();
  }
});

const links = computed(() => navigation.value
  ?.filter(item => item.children?.length)
  .map(item => ({ label: item.title, icon: item.icon, to: item.children![0]!.path })));
</script>

<template>
  <LazyUContentSearch
    :search="search"
    :search-status="status"
    :links="links"
    :navigation="navigation ?? undefined"
    color-mode
  />
</template>
