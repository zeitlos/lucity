<script setup lang="ts">
import manifest from '~~/public/img/compare/manifest.json';
import { comparisonDescription, comparisonGroups, formatComparisonDate, securityScans } from '~/utils/comparisons';
import type { Cell, Comparison } from '~/utils/comparisons/types';

const props = defineProps<{
  comparison: Comparison;
}>();

const repository = 'https://github.com/zeitlos/lucity';

const groups = computed(() => comparisonGroups(props.comparison));
const scans = computed(() => groups.value.flatMap(group => group.rows).filter(row => securityScans.keys.includes(row.key)));
const markLabels = { yes: 'Yes', partly: 'Partly', no: 'No', info: '' };

function label(cell: Cell) {
  return cell.label ?? markLabels[cell.mark];
}
const checked = computed(() => formatComparisonDate(props.comparison.checked));
const editUrl = computed(() => `${repository}/edit/main/docs/app/utils/comparisons/${props.comparison.key}.ts`);
const issueUrl = `${repository}/issues/new`;
const captured = computed(() => props.comparison.key in manifest);
const smallApp = computed(() => props.comparison.prices.find(price => price.setup === 'Small production app'));
const lucityHosting = 'Germany';
const guides = [
  { title: 'Next.js', to: '/docs/guides/nextjs' },
  { title: 'Nuxt', to: '/docs/guides/nuxt' },
  { title: 'SvelteKit', to: '/docs/guides/sveltekit' },
  { title: 'Astro', to: '/docs/guides/astro' },
  { title: 'Express', to: '/docs/guides/express' },
  { title: 'FastAPI', to: '/docs/guides/fastapi' },
  { title: 'Django', to: '/docs/guides/django' },
  { title: 'Laravel', to: '/docs/guides/laravel' },
  { title: 'Go', to: '/docs/guides/go' },
];

const contents = computed(() => [
  { id: 'short', text: 'In short' },
  ...(scans.value.length > 0 ? [{ id: 'security', text: 'Security scans' }] : []),
  ...(props.comparison.background ? [{ id: 'background', text: props.comparison.background.title }] : []),
  ...(captured.value ? [{ id: 'screens', text: 'Side by side' }] : []),
  { id: 'features', text: 'Feature by feature' },
  { id: 'ahead', text: 'Where each is ahead' },
  ...(props.comparison.europe ? [{ id: 'europe', text: 'Hosting in the EU' }] : []),
  { id: 'cost', text: 'What it costs' },
  { id: 'move', text: `Moving from ${props.comparison.name}` },
  { id: 'history', text: 'Page history' },
]);

function jump(event: MouseEvent) {
  if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  const link = (event.target as Element).closest<HTMLAnchorElement>('a[href^="#"]');
  const target = link && document.getElementById(link.hash.slice(1));
  if (!target) return;
  event.preventDefault();
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  target.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth' });
  history.replaceState(history.state, '', link.hash);
}

useSeo({
  title: props.comparison.title,
  description: comparisonDescription(props.comparison),
  type: 'article',
  modifiedAt: props.comparison.checked,
  breadcrumbs: [
    { title: 'Comparisons', path: '/comparisons' },
    { title: props.comparison.name, path: `/comparisons/${props.comparison.slug}` },
  ],
});
</script>

<template>
  <article class="pb-28 md:pb-36 xl:grid xl:grid-cols-[minmax(16rem,1fr)_minmax(0,var(--container-content))_minmax(0,1fr)]" @click="jump">
    <header class="relative mx-auto w-full max-w-content px-6 pt-20 sm:pt-28 xl:col-start-2">
      <nav aria-label="Breadcrumb" class="text-[15px] text-neutral-600 dark:text-neutral-400">
        <NuxtLink to="/comparisons" class="underline decoration-stone-400 decoration-1 underline-offset-4 hover:decoration-current">Comparisons</NuxtLink>
        <span aria-hidden="true" class="mx-2">/</span>
        <span>{{ comparison.name }}</span>
      </nav>

      <div class="mt-8 flex items-center gap-3.5 text-[26px]" aria-hidden="true">
        <span class="flex size-14 items-center justify-center rounded-2xl border border-default bg-white/60 dark:bg-white/5"><ComparePlatformIcon name="Lucity" icon="" lucity /></span>
        <span class="font-display text-2xl text-neutral-500 italic dark:text-neutral-400">and</span>
        <span class="flex size-14 items-center justify-center rounded-2xl border border-default bg-white/60 text-[30px] text-neutral-900 dark:bg-white/5 dark:text-neutral-100"><ComparePlatformIcon :name="comparison.name" :icon="comparison.icon" /></span>
      </div>

      <h1 class="mt-7 font-display text-4xl/[1.15] text-neutral-800 sm:text-5xl/[1.1] md:text-6xl/[1.1] lg:text-7xl/22 dark:text-neutral-100" :class="{ 'min-[90rem]:max-w-180': comparison.take }">
        {{ comparison.heading }}
      </h1>
      <p class="mt-7 max-w-4xl text-xl leading-relaxed text-neutral-700 sm:text-2xl sm:leading-relaxed dark:text-neutral-300" :class="{ 'min-[90rem]:max-w-180': comparison.take }">
        {{ comparison.intro }}
      </p>
      <p class="mt-4 max-w-4xl text-lg/relaxed text-neutral-600 dark:text-neutral-400" :class="{ 'min-[90rem]:max-w-180': comparison.take }">
        We build Lucity, so we aren't neutral. We try to be as objective as we can anyway: this is not a “versus” page, and {{ comparison.respect }}
        If you spot something wrong or out of date,
        <a :href="editUrl" target="_blank" rel="noopener" class="font-semibold text-neutral-900 underline decoration-1 underline-offset-4 dark:text-neutral-100">edit this page on GitHub</a>
        or
        <a :href="issueUrl" target="_blank" rel="noopener" class="font-semibold text-neutral-900 underline decoration-1 underline-offset-4 dark:text-neutral-100">open an issue</a>.
      </p>

      <dl class="mt-11 grid grid-cols-1 border-y border-default sm:grid-cols-2 lg:grid-cols-[repeat(3,minmax(0,1fr))_auto]">
        <div class="py-4 pr-5">
          <dt class="text-sm text-neutral-600 dark:text-neutral-400">Last checked</dt>
          <dd class="mt-1 font-semibold text-neutral-900 dark:text-neutral-100">{{ checked }}</dd>
        </div>
        <div v-if="smallApp" class="py-4 pr-5">
          <dt class="text-sm text-neutral-600 dark:text-neutral-400">
            <UPopover mode="hover" :open-delay="150" :close-delay="80" :content="{ side: 'top' }" :ui="{ content: 'w-72 p-3.5' }">
              <button type="button" class="inline-flex cursor-help items-center gap-1 hover:text-neutral-900 dark:hover:text-neutral-100">
                Cost
                <UIcon name="i-lucide-info" class="size-3.5" aria-hidden="true" />
              </button>
              <template #content>
                <p class="text-sm/relaxed text-neutral-700 dark:text-neutral-300">
                  <strong class="font-semibold text-neutral-900 dark:text-neutral-100">A small production app, per month.</strong>
                  {{ smallApp.detail }}
                </p>
              </template>
            </UPopover>
          </dt>
          <dd class="mt-1 grid grid-cols-[auto_1fr] gap-x-3">
            <span class="text-neutral-600 dark:text-neutral-400">{{ comparison.name }}</span>
            <span class="font-semibold text-neutral-900 dark:text-neutral-100">{{ smallApp.other }}</span>
            <span class="text-neutral-600 dark:text-neutral-400">Lucity</span>
            <span class="font-semibold text-neutral-900 dark:text-neutral-100">{{ smallApp.lucity }}</span>
          </dd>
        </div>
        <div class="py-4 pr-5">
          <dt class="text-sm text-neutral-600 dark:text-neutral-400">Hosted in</dt>
          <dd class="mt-1 grid grid-cols-[auto_1fr] gap-x-3">
            <span class="text-neutral-600 dark:text-neutral-400">{{ comparison.name }}</span>
            <span class="font-semibold text-neutral-900 dark:text-neutral-100">{{ comparison.hosting }}</span>
            <span class="text-neutral-600 dark:text-neutral-400">Lucity</span>
            <span class="font-semibold text-neutral-900 dark:text-neutral-100">{{ lucityHosting }}</span>
          </dd>
        </div>
        <div class="py-4">
          <dt class="text-sm text-neutral-600 dark:text-neutral-400">Changes</dt>
          <dd class="mt-1 font-semibold text-neutral-900 dark:text-neutral-100">
            <a href="#history" class="underline decoration-1 underline-offset-4">Page history</a>
          </dd>
        </div>
      </dl>

      <CompareHotTake v-if="comparison.take" :take="comparison.take" class="mt-12 max-w-lg min-[90rem]:absolute min-[90rem]:top-40 min-[90rem]:right-10 min-[90rem]:m-0 min-[90rem]:w-96" />
    </header>

    <aside class="hidden xl:col-start-1 xl:row-start-2 xl:flex xl:justify-end xl:px-6">
      <CompareContents :links="contents" class="sticky top-28 mt-28 w-52 self-start" />
    </aside>

    <div class="mx-auto w-full max-w-content min-w-0 px-6 xl:col-start-2 xl:row-start-2 [&_h2]:scroll-mt-28">
      <section class="mt-24 lg:mt-28" aria-labelledby="short">
        <h2 id="short" class="font-display text-4xl leading-tight text-neutral-800 lg:text-5xl lg:leading-tight dark:text-neutral-100">
          In short
        </h2>
        <p v-for="paragraph in comparison.short" :key="paragraph" class="mt-5 max-w-4xl text-xl/relaxed text-neutral-700 dark:text-neutral-300">
          {{ paragraph }}
        </p>
        <div class="mt-11 grid gap-x-14 gap-y-10 lg:grid-cols-2">
          <div>
            <h3 class="flex items-center gap-2.5 text-lg font-semibold text-neutral-900 dark:text-neutral-100">
              <ComparePlatformIcon :name="comparison.name" :icon="comparison.icon" />{{ comparison.name }} is the better fit if
            </h3>
            <ul class="mt-3.5 border-b border-default">
              <li v-for="item in comparison.fitOther" :key="item" class="border-t border-default py-3 text-[17px]/normal text-neutral-700 dark:text-neutral-300">
                {{ item }}
              </li>
            </ul>
          </div>
          <div>
            <h3 class="flex items-center gap-2.5 text-lg font-semibold text-neutral-900 dark:text-neutral-100">
              <ComparePlatformIcon name="Lucity" icon="" lucity />Lucity is the better fit if
            </h3>
            <ul class="mt-3.5 border-b border-default">
              <li v-for="item in comparison.fitLucity" :key="item" class="border-t border-default py-3 text-[17px]/normal text-neutral-700 dark:text-neutral-300">
                {{ item }}
              </li>
            </ul>
          </div>
        </div>
      </section>

      <section v-if="scans.length > 0" class="mt-28" aria-labelledby="security">
        <h2 id="security" class="font-display text-3xl leading-tight text-neutral-800 md:text-4xl dark:text-neutral-100">
          {{ securityScans.title }}
        </h2>
        <p class="mt-5 max-w-4xl text-lg/relaxed text-neutral-600 dark:text-neutral-400">
          {{ securityScans.intro }}
        </p>
        <div class="mt-9 border-b border-default">
          <div class="hidden grid-cols-[24%_38%_38%] py-3.5 text-[15px] font-semibold text-neutral-600 md:grid dark:text-neutral-400">
            <span>Feature</span>
            <span class="inline-flex items-center gap-2"><ComparePlatformIcon :name="comparison.name" :icon="comparison.icon" />{{ comparison.name }}</span>
            <span class="inline-flex items-center gap-2"><ComparePlatformIcon name="Lucity" icon="" lucity />Lucity</span>
          </div>
          <dl>
            <div v-for="row in scans" :key="row.key" class="border-t border-default py-3.5 md:grid md:grid-cols-[24%_38%_38%]">
              <dt class="pr-4 font-semibold text-neutral-900 dark:text-neutral-100">{{ row.name }}</dt>
              <dd
                v-for="side in [{ key: 'other', name: comparison.name, icon: comparison.icon, cell: row.other }, { key: 'lucity', name: 'Lucity', icon: '', cell: row.lucity }]"
                :key="side.key"
                class="mt-2 flex items-start gap-2.5 pr-5 text-[15px]/snug md:mt-0 md:text-base/snug"
              >
                <span class="inline-flex w-22 shrink-0 items-center gap-1.5 text-neutral-600 md:hidden dark:text-neutral-400">
                  <ComparePlatformIcon :name="side.name" :icon="side.icon" :lucity="side.key === 'lucity'" />{{ side.name }}
                </span>
                <CompareMark :mark="side.cell.mark" />
                <span>
                  <span class="font-semibold text-neutral-900 dark:text-neutral-100">{{ label(side.cell) }}</span>
                  <span v-if="side.cell.text" class="text-neutral-600 dark:text-neutral-400"><template v-if="label(side.cell)"> · </template>{{ side.cell.text }}</span>
                  <a
                    v-if="side.cell.href"
                    :href="side.cell.href"
                    target="_blank"
                    rel="noopener"
                    class="ml-1.5 inline-flex items-center gap-0.5 text-[13px] whitespace-nowrap text-neutral-600 underline decoration-stone-400 decoration-1 underline-offset-4 hover:decoration-current dark:text-neutral-400"
                  >source<UIcon name="i-lucide-arrow-up-right" class="size-3.5" /></a>
                </span>
              </dd>
            </div>
          </dl>
        </div>
      </section>

      <section v-if="comparison.background" class="mt-28" aria-labelledby="background">
        <h2 id="background" class="font-display text-3xl leading-tight text-neutral-800 md:text-4xl dark:text-neutral-100">
          {{ comparison.background.title }}
        </h2>
        <p class="mt-5 max-w-4xl text-lg/relaxed text-neutral-600 dark:text-neutral-400">
          {{ comparison.background.intro }}
        </p>
        <div class="mt-8 rounded-2xl border border-default bg-neutral-50 px-5 py-2 sm:px-8 lg:py-6 dark:bg-neutral-900">
          <div class="grid lg:grid-cols-[8rem_repeat(3,minmax(0,1fr))] lg:gap-x-8">
            <div class="hidden lg:block" />
            <div v-for="column in comparison.background.columns" :key="column.name" class="hidden pb-4 lg:block">
              <p class="font-semibold text-neutral-900 dark:text-neutral-100">{{ column.name }}</p>
              <p class="mt-0.5 text-[15px] text-neutral-600 tabular-nums dark:text-neutral-400">{{ column.price }}</p>
            </div>
            <template v-for="(row, rowIndex) in comparison.background.rows" :key="row.name">
              <div class="flex items-baseline gap-3 pt-6 pb-2 lg:block lg:border-t lg:border-default lg:py-5" :class="{ 'border-t border-default': rowIndex > 0 }">
                <p class="font-display text-2xl text-neutral-900 lg:text-3xl dark:text-neutral-100">{{ row.name }}</p>
                <p class="text-[15px] text-neutral-600 lg:mt-1 dark:text-neutral-400">{{ row.note }}</p>
              </div>
              <div v-for="(cell, cellIndex) in row.cells" :key="cellIndex" class="py-3 lg:border-t lg:border-default lg:py-5" :class="{ 'pb-6 lg:pb-5': cellIndex === row.cells.length - 1 }">
                <p class="mb-1.5 flex flex-wrap gap-x-2 text-sm lg:hidden">
                  <span class="font-semibold text-neutral-900 dark:text-neutral-100">{{ comparison.background.columns[cellIndex]?.name }}</span>
                  <span class="text-neutral-600 dark:text-neutral-400">{{ comparison.background.columns[cellIndex]?.price }}</span>
                </p>
                <p class="flex items-center gap-1.5 text-[17px] font-semibold" :class="cell.off ? 'text-neutral-500' : 'text-neutral-900 dark:text-neutral-100'">
                  <UIcon v-if="cell.off" name="i-lucide-ban" class="size-4 shrink-0" />
                  {{ cell.title }}
                </p>
                <p class="mt-1 text-[15px]/relaxed" :class="cell.off ? 'text-neutral-500' : 'text-neutral-600 dark:text-neutral-400'">
                  {{ cell.text }}
                </p>
                <p v-if="cell.compared" class="mt-2.5 flex items-center gap-1.5 text-sm font-semibold text-primary-700 dark:text-primary-400">
                  <UIcon name="i-lucide-scale" class="size-4 shrink-0" />
                  Compared on this page
                </p>
              </div>
            </template>
          </div>
        </div>
        <p class="mt-5 max-w-4xl text-base/relaxed text-neutral-600 dark:text-neutral-400">
          {{ comparison.background.foot }}
          More in <a :href="comparison.background.link.href" target="_blank" rel="noopener" class="font-semibold text-neutral-900 underline decoration-1 underline-offset-4 dark:text-neutral-100">{{ comparison.background.link.text }}</a>.
        </p>
      </section>

      <section v-if="captured" class="mt-28" aria-labelledby="screens">
        <h2 id="screens" class="font-display text-4xl leading-tight text-neutral-800 lg:text-5xl lg:leading-tight dark:text-neutral-100">
          See them side by side
        </h2>
        <p class="mt-5 max-w-3xl text-lg text-neutral-600 dark:text-neutral-400">
          {{ comparison.shotsIntro }}
        </p>
        <CompareShots :platform="comparison.key" :name="comparison.name" :icon="comparison.icon" :shots="comparison.shots" />
      </section>

      <section class="mt-28" aria-labelledby="features">
        <h2 id="features" class="font-display text-4xl leading-tight text-neutral-800 lg:text-5xl lg:leading-tight dark:text-neutral-100">
          Feature by feature
        </h2>
        <p class="mt-5 max-w-3xl text-lg text-neutral-600 dark:text-neutral-400">
          {{ comparison.tableIntro }}
        </p>
        <CompareTable :groups="groups" :name="comparison.name" :icon="comparison.icon" />
        <p class="mt-6 max-w-3xl text-[15px] text-neutral-600 dark:text-neutral-400">
          {{ comparison.tableFoot }}
        </p>
      </section>

      <section class="mt-28" aria-labelledby="ahead">
        <div class="grid gap-x-16 gap-y-14 lg:grid-cols-2">
          <div v-for="(column, index) in [{ title: `Where ${comparison.name} is ahead`, points: comparison.aheadOther }, { title: 'Where Lucity is ahead', points: comparison.aheadLucity }]" :key="column.title">
            <h2 :id="index === 0 ? 'ahead' : undefined" class="font-display text-3xl leading-tight text-neutral-800 md:text-4xl dark:text-neutral-100">
              {{ column.title }}
            </h2>
            <ul class="mt-6 border-b border-default">
              <li v-for="point in column.points" :key="point.title" class="border-t border-default py-3.5 text-[17px]/normal text-neutral-700 dark:text-neutral-300">
                <strong class="font-semibold text-neutral-900 dark:text-neutral-100">{{ point.title }}</strong> {{ point.text }}
              </li>
            </ul>
          </div>
        </div>
        <div class="mt-16 max-w-4xl">
          <h2 class="font-display text-3xl leading-tight text-neutral-800 md:text-4xl dark:text-neutral-100">
            Where they simply differ
          </h2>
          <ul class="mt-6 border-b border-default">
            <li v-for="point in comparison.differ" :key="point.title" class="border-t border-default py-3.5 text-[17px]/normal text-neutral-700 dark:text-neutral-300">
              <strong class="font-semibold text-neutral-900 dark:text-neutral-100">{{ point.title }}</strong> {{ point.text }}
            </li>
          </ul>
        </div>
      </section>

      <section v-if="comparison.europe" class="mt-28" aria-labelledby="europe">
        <h2 id="europe" class="font-display text-3xl leading-tight text-neutral-800 md:text-4xl dark:text-neutral-100">
          Does {{ comparison.name }} host in the EU?
        </h2>
        <p class="mt-5 max-w-4xl text-lg/relaxed text-neutral-700 dark:text-neutral-300">
          {{ comparison.europe }}
        </p>
      </section>

      <section class="mt-28" aria-labelledby="cost">
        <h2 id="cost" class="font-display text-4xl leading-tight text-neutral-800 lg:text-5xl lg:leading-tight dark:text-neutral-100">
          Is Lucity cheaper than {{ comparison.name }}?
        </h2>
        <p class="mt-5 max-w-4xl text-lg/relaxed text-neutral-600 dark:text-neutral-400">
          {{ comparison.priceIntro }}
        </p>
        <div class="mt-9 overflow-x-auto">
          <table class="w-full min-w-2xl border-collapse text-left">
            <colgroup>
              <col class="w-[46%]">
              <col class="w-[27%]">
              <col class="w-[27%]">
            </colgroup>
            <thead>
              <tr class="text-[15px] text-neutral-600 dark:text-neutral-400">
                <th scope="col" class="py-3 pr-4 font-semibold">Setup, per month</th>
                <th scope="col" class="py-3 pr-4 text-right font-semibold">
                  <span class="inline-flex items-center gap-2"><ComparePlatformIcon :name="comparison.name" :icon="comparison.icon" />{{ comparison.name }}</span>
                </th>
                <th scope="col" class="py-3 text-right font-semibold">
                  <span class="inline-flex items-center gap-2"><ComparePlatformIcon name="Lucity" icon="" lucity />Lucity</span>
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="price in comparison.prices" :key="price.setup" class="border-t border-default align-top">
                <th scope="row" class="py-4 pr-6 font-normal">
                  <span class="block text-[17px] font-semibold text-neutral-900 dark:text-neutral-100">{{ price.setup }}</span>
                  <span class="mt-0.5 block text-[15px] text-neutral-600 dark:text-neutral-400">{{ price.detail }}</span>
                </th>
                <td class="py-4 pr-4 text-right">
                  <span class="block font-display text-3xl text-neutral-800 tabular-nums dark:text-neutral-100">{{ price.other }}</span>
                  <span class="mt-1 block text-sm text-neutral-600 dark:text-neutral-400">{{ price.otherNote }}</span>
                </td>
                <td class="py-4 text-right">
                  <span class="block font-display text-3xl text-neutral-800 tabular-nums dark:text-neutral-100">{{ price.lucity }}</span>
                  <span class="mt-1 block text-sm text-neutral-600 dark:text-neutral-400">{{ price.lucityNote }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <details class="group mt-6 border-y border-default py-1">
          <summary class="flex min-h-11 cursor-pointer list-none items-center justify-between gap-4 font-semibold text-neutral-900 dark:text-neutral-100 [&::-webkit-details-marker]:hidden">
            How we worked these out
            <UIcon name="i-lucide-chevron-down" class="size-5 shrink-0 transition-transform duration-300 ease-out group-open:rotate-180 motion-reduce:transition-none" />
          </summary>
          <p class="max-w-4xl pb-4 text-base/relaxed text-neutral-700 dark:text-neutral-300">
            {{ comparison.priceMethod }}
            For your own numbers, use the <NuxtLink to="/pricing" class="font-semibold underline decoration-1 underline-offset-4">calculator on the pricing page</NuxtLink>.
          </p>
        </details>
      </section>

      <section class="mt-28" aria-labelledby="move">
        <h2 id="move" class="font-display text-4xl leading-tight text-neutral-800 lg:text-5xl lg:leading-tight dark:text-neutral-100">
          Moving from {{ comparison.name }}
        </h2>
        <p class="mt-5 max-w-4xl text-lg/relaxed text-neutral-600 dark:text-neutral-400">
          {{ comparison.moveIntro }}
        </p>
        <div class="mt-10 grid items-start gap-x-16 gap-y-10 lg:grid-cols-2">
          <table class="w-full border-collapse text-left text-base">
            <thead>
              <tr class="text-[15px] text-neutral-600 dark:text-neutral-400">
                <th scope="col" class="py-3 pr-4 font-semibold">On {{ comparison.name }}</th>
                <th scope="col" class="py-3 font-semibold">On Lucity</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="[theirs, ours] in comparison.map" :key="theirs" class="border-t border-default align-top">
                <td class="py-3 pr-4 font-semibold text-neutral-900 dark:text-neutral-100">{{ theirs }}</td>
                <td class="py-3 text-neutral-700 dark:text-neutral-300">{{ ours }}</td>
              </tr>
            </tbody>
          </table>
          <ol class="border-b border-default">
            <li v-for="(step, index) in comparison.steps" :key="step" class="grid grid-cols-[2rem_1fr] gap-1 border-t border-default py-3.5 text-[17px]/normal text-neutral-700 dark:text-neutral-300">
              <span class="font-mono text-[15px] text-neutral-500">{{ index + 1 }}</span>
              <span>{{ step }}</span>
            </li>
          </ol>
        </div>
        <p class="mt-8 max-w-4xl text-lg/relaxed text-neutral-700 dark:text-neutral-300">
          The framework guides cover the details for
          <template v-for="(guide, index) in guides" :key="guide.to">
            <NuxtLink :to="guide.to" class="font-semibold text-neutral-900 underline decoration-1 underline-offset-4 dark:text-neutral-100">{{ guide.title }}</NuxtLink>{{ index === guides.length - 1 ? '.' : index === guides.length - 2 ? ' and ' : ', ' }}
          </template>
        </p>
      </section>

      <section id="history" class="mt-28 scroll-mt-28" aria-labelledby="history-title">
        <h2 id="history-title" class="font-display text-3xl leading-tight text-neutral-800 md:text-4xl dark:text-neutral-100">
          Page history
        </h2>
        <ul class="mt-6 border-b border-default">
          <li v-for="entry in comparison.history" :key="entry.date + entry.text" class="flex flex-wrap gap-x-7 gap-y-1 border-t border-default py-3 text-base">
            <span class="w-40 shrink-0 font-mono text-sm text-neutral-600 dark:text-neutral-400">{{ formatComparisonDate(entry.date) }}</span>
            <span class="flex-1 text-neutral-700 dark:text-neutral-300">{{ entry.text }}</span>
          </li>
        </ul>
        <p class="mt-6 text-lg text-neutral-700 dark:text-neutral-300">
          Something here wrong or out of date?
          <a :href="editUrl" target="_blank" rel="noopener" class="font-semibold text-neutral-900 underline decoration-1 underline-offset-4 dark:text-neutral-100">Edit this page on GitHub</a>
          or
          <a :href="issueUrl" target="_blank" rel="noopener" class="font-semibold text-neutral-900 underline decoration-1 underline-offset-4 dark:text-neutral-100">open an issue</a>.
        </p>
      </section>
    </div>
  </article>
</template>
