import { comparisonCheckedOn, comparisons } from '../../app/utils/comparisons';

const comparisonDates: Record<string, string> = {
  '/comparisons': comparisonCheckedOn,
  ...Object.fromEntries(comparisons.map(comparison => [`/comparisons/${comparison.slug}`, comparison.checked])),
};

export default defineNitroPlugin((nitroApp) => {
  const contentDates = (useRuntimeConfig().public as unknown as Record<string, unknown>).contentDates as Record<string, string> | undefined;

  nitroApp.hooks.hook('sitemap:resolved', (ctx) => {
    for (const url of ctx.urls) {
      const path = new URL(url.loc, 'https://lucity.cloud').pathname;
      const date = contentDates?.[path] ?? comparisonDates[path];
      if (date) url.lastmod = date.split('T')[0];
    }
  });
});
