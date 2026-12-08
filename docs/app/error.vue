<script setup lang="ts">
import type { NuxtError } from '#app';

const props = defineProps<{
  error: NuxtError;
}>();

const notFound = computed(() => props.error.statusCode === 404);
const title = computed(() => notFound.value ? 'Page not found' : 'Something went wrong');
const message = computed(() => notFound.value ? 'We are sorry but this page could not be found.' : 'We are sorry, this page failed to load.');

useSeoMeta({
  title,
  description: message,
});
</script>

<template>
  <UApp>
    <NuxtLayout name="landing">
      <UError :error="{ ...error, statusMessage: title, message }" />
    </NuxtLayout>
    <ClientOnly>
      <SiteSearch />
    </ClientOnly>
  </UApp>
</template>
