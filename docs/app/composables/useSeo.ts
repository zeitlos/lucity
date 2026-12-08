import type { MaybeRefOrGetter } from 'vue';

const siteUrl = 'https://lucity.cloud';

interface Breadcrumb {
  title: string;
  path: string;
}

interface SeoOptions {
  title: MaybeRefOrGetter<string | undefined>;
  description: MaybeRefOrGetter<string | undefined>;
  type?: 'website' | 'article';
  markdown?: boolean;
  publishedAt?: string;
  modifiedAt?: string;
  author?: string;
  breadcrumbs?: MaybeRefOrGetter<Breadcrumb[] | undefined>;
}

export function useSeo(options: SeoOptions) {
  const route = useRoute();
  const path = route.path === '/' ? '' : route.path.replace(/\/$/, '');
  const url = `${siteUrl}${path}`;

  useSeoMeta({
    title: options.title,
    description: options.description,
    ogTitle: options.title,
    ogDescription: options.description,
    ogType: options.type ?? 'article',
    ogUrl: url,
    articlePublishedTime: options.publishedAt,
    articleModifiedTime: options.modifiedAt,
  });

  useHead({
    link: [
      { rel: 'canonical' as const, href: url },
      ...(options.markdown ? [{ rel: 'alternate' as const, type: 'text/markdown', href: `${siteUrl}/raw${path}.md` }] : []),
    ],
    script: computed(() => {
      const graph: Record<string, unknown>[] = [];
      const breadcrumbs = toValue(options.breadcrumbs);
      if (breadcrumbs?.length) {
        graph.push({
          '@type': 'BreadcrumbList',
          'itemListElement': breadcrumbs.map((item, index) => ({
            '@type': 'ListItem',
            'position': index + 1,
            'name': item.title,
            'item': `${siteUrl}${item.path}`,
          })),
        });
      }
      if (options.type === 'article' && (options.publishedAt || options.modifiedAt)) {
        const organization = { '@id': `${siteUrl}/#organization` };
        graph.push({
          '@type': 'Article',
          'headline': toValue(options.title),
          'description': toValue(options.description),
          'url': url,
          'mainEntityOfPage': url,
          'datePublished': options.publishedAt,
          'dateModified': options.modifiedAt ?? options.publishedAt,
          'author': options.author ? { '@type': 'Person', 'name': options.author } : organization,
          'publisher': organization,
        });
      }
      return graph.map(item => ({
        type: 'application/ld+json',
        innerHTML: JSON.stringify({ '@context': 'https://schema.org', ...item }),
      }));
    }),
  });
}
