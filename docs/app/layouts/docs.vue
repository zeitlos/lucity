<script setup lang="ts">
provide('navigation', await useContentSectionNavigation());
</script>

<template>
  <div class="[--ui-header-height:84px]">
    <AnnouncementBanner />
    <LandingNav />
    <UMain>
      <UContainer>
        <UPage>
          <template #left>
            <UPageAside>
              <DocsAsideLeftBody />
            </UPageAside>
          </template>
          <slot />
        </UPage>
      </UContainer>
    </UMain>
    <SiteFooter plain />
  </div>
</template>
