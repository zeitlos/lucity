import { fileURLToPath } from 'node:url';

const repository = fileURLToPath(new URL('..', import.meta.url)).replace(/\/$/, '');

export default defineNuxtConfig({
  modules: ['@nuxt/ui', '@nuxt/content', '@nuxt/image', '@nuxtjs/sitemap', 'nuxt-og-image', 'nuxt-llms'],
  compatibilityDate: '2025-07-22',
  $development: {
    runtimeConfig: {
      public: {
        reviewFolder: repository
      }
    },
    vite: {
      server: {
        fs: {
          allow: [repository]
        }
      }
    }
  },
  css: ['~/app.css', '~/assets/css/fonts.css'],
  site: {
    url: 'https://lucity.cloud',
    name: 'Lucity'
  },
  sitemap: {
    xsl: false
  },
  image: {
    providers: {
      none: { provider: 'none' }
    }
  },
  fonts: {
    families: [
      { name: 'Mona Sans', provider: 'none' },
      { name: 'Mona Sans Condensed', provider: 'none' },
      { name: 'Redaction', provider: 'none' },
      { name: 'Redaction 10', provider: 'none' },
      { name: 'Redaction 20', provider: 'none' },
      { name: 'Redaction 35', provider: 'none' },
      { name: 'Redaction 50', provider: 'none' },
      { name: 'Redaction 70', provider: 'none' },
      { name: 'Redaction 100', provider: 'none' }
    ]
  },
  icon: {
    provider: 'iconify',
    clientBundle: {
      scan: true
    }
  },
  ogImage: {
    zeroRuntime: true
  },
  llms: {
    domain: 'https://lucity.cloud',
    title: 'Lucity',
    description: 'The European open source alternative to Vercel, Heroku and Railway. Connect a repo and Lucity runs it, with databases, domains, backups and scaling built in. Made in Switzerland, hosted in the EU, and your whole stack stays yours to move anywhere.',
    full: {
      title: 'Lucity',
      description: 'The complete Lucity documentation, use cases, comparisons, blog and legal pages in one file.'
    },
    sections: [
      { title: 'Docs', contentCollection: 'docs', contentFilters: [{ field: 'extension', operator: '=', value: 'md' }] },
      { title: 'Solutions', contentCollection: 'solutions', contentFilters: [{ field: 'extension', operator: '=', value: 'md' }] },
      { title: 'Blog', contentCollection: 'blog', contentFilters: [{ field: 'extension', operator: '=', value: 'md' }] },
      { title: 'Legal', contentCollection: 'legal', contentFilters: [{ field: 'extension', operator: '=', value: 'md' }] }
    ]
  },
  nitro: {
    prerender: {
      crawlLinks: true,
      autoSubfolderIndex: false,
      routes: ['/', '/llms.txt', '/llms-full.txt'],
      ignore: ['/app']
    }
  },
  mdc: {
    highlight: {
      shikiEngine: 'javascript'
    }
  },
  content: {
    experimental: {
      sqliteConnector: 'native'
    },
    build: {
      markdown: {
        // Code blocks stay dark in both colour modes, so one theme everywhere.
        highlight: {
          theme: {
            default: 'gruvbox-dark-medium',
            light: 'gruvbox-dark-medium',
            dark: 'gruvbox-dark-medium',
          },
          langs: [
            'bash',
            'css',
            'diff',
            'dockerfile',
            'go',
            'html',
            'ini',
            'js',
            'json',
            'jsonc',
            'md',
            'mdc',
            'php',
            'python',
            'shell',
            'sql',
            'svelte',
            'toml',
            'ts',
            'tsx',
            'vue',
            'yaml',
          ],
        },
        remarkPlugins: {
          'remark-mdc': {
            options: {
              autoUnwrap: true,
            },
          },
        },
        rehypePlugins: {
          'rehype-external-links': false,
        },
      },
    },
  },
  app: {
    head: {
      titleTemplate: '%s | Lucity',
      htmlAttrs: {
        lang: 'en'
      },
      script: [
        {
          type: 'application/ld+json',
          innerHTML: JSON.stringify({
            '@context': 'https://schema.org',
            '@type': 'Organization',
            '@id': 'https://lucity.cloud/#organization',
            name: 'Lucity',
            url: 'https://lucity.cloud',
            logo: 'https://lucity.cloud/logo-light.png?v=4',
            description: 'The European open source alternative to Vercel, Heroku, and Railway. Deploy anything, own your stack.',
            address: {
              '@type': 'PostalAddress',
              addressLocality: 'Bern',
              addressCountry: 'CH'
            },
            areaServed: 'Europe',
            sameAs: [
              'https://github.com/zeitlos/lucity',
              'https://www.linkedin.com/company/lucity/'
            ],
            parentOrganization: {
              '@type': 'Organization',
              name: 'zeitlos',
              sameAs: [
                'https://www.linkedin.com/company/zeitlossoftware',
                'https://github.com/zeitlos'
              ]
            }
          })
        },
        {
          type: 'application/ld+json',
          innerHTML: JSON.stringify({
            '@context': 'https://schema.org',
            '@type': 'SoftwareApplication',
            '@id': 'https://lucity.cloud/#software',
            name: 'Lucity',
            applicationCategory: 'DeveloperApplication',
            operatingSystem: 'Web-based',
            url: 'https://lucity.cloud',
            description: 'The European open source alternative to Vercel, Heroku, and Railway. Deploy anything, own your stack.',
            publisher: { '@id': 'https://lucity.cloud/#organization' },
            offers: {
              '@type': 'AggregateOffer',
              priceCurrency: 'EUR',
              lowPrice: '0',
              highPrice: '25',
              offerCount: '3'
            }
          })
        },
        ...(process.env.NODE_ENV === 'production'
          ? [{ src: 'https://p.lucity.cloud/api/script.js', defer: true, 'data-site-id': '42cfa77ed96d' }]
          : [])
      ],
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg?v=3' },
        { rel: 'icon', type: 'image/png', sizes: '32x32', href: '/favicon-32x32.png?v=3' },
        { rel: 'icon', type: 'image/png', sizes: '96x96', href: '/favicon-96x96.png?v=3' },
        { rel: 'apple-touch-icon', sizes: '180x180', href: '/apple-touch-icon.png?v=3' },
        { rel: 'manifest', href: '/site.webmanifest' }
      ],
      meta: [
        { property: 'og:image', content: 'https://lucity.cloud/img/og.jpg?v=4' },
        { property: 'og:image:width', content: '1280' },
        { property: 'og:image:height', content: '640' },
        { property: 'og:image:type', content: 'image/jpeg' },
        { property: 'og:image:alt', content: 'Lucity: Deploy anything. Own your stack.' },
        { property: 'og:type', content: 'website' },
        { property: 'og:site_name', content: 'Lucity' },
        { property: 'og:locale', content: 'en' },
        { name: 'twitter:card', content: 'summary_large_image' },
        { name: 'twitter:image', content: 'https://lucity.cloud/img/og.jpg?v=4' },
        { name: 'twitter:image:alt', content: 'Lucity: Deploy anything. Own your stack.' },
        { name: 'robots', content: 'index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1' },
        { name: 'theme-color', content: '#301c0e' }
      ]
    }
  }
});
