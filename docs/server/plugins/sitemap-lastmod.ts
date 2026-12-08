import { comparisons } from '../../app/utils/comparisons';

function latest(dates: string[]) {
  return dates.reduce((newest, date) => (date > newest ? date : newest));
}

const comparisonDates: Record<string, string> = Object.fromEntries(
  comparisons.map(comparison => [`/comparisons/${comparison.slug}`, latest(comparison.history.map(entry => entry.date))]),
);
comparisonDates['/comparisons'] = latest(Object.values(comparisonDates));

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
