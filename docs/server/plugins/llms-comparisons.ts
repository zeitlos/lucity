import { comparisonDescription, comparisonGroups, comparisons, formatComparisonDate, securityScans } from '../../app/utils/comparisons';
import type { Cell, Comparison, Point } from '../../app/utils/comparisons/types';

const labels = { yes: 'Yes', partly: 'Partly', no: 'No', info: '' };

function escape(text: string) {
  return text.replaceAll('|', '\\|');
}

function cell(value: Cell) {
  const label = value.label ?? labels[value.mark];
  const text = [label, value.text].filter(Boolean).join(', ');
  const source = value.href ? ` ([source](${value.href}))` : '';
  return escape(text + source);
}

function points(title: string, list: Point[]) {
  return [`## ${title}`, '', ...list.map(point => `- **${point.title}** ${point.text}`)].join('\n');
}

function markdown(comparison: Comparison, domain: string) {
  const name = comparison.name;
  const features = comparisonGroups(comparison).map(group => [
    `### ${group.title}`,
    '',
    `| Feature | Lucity | ${name} |`,
    '| --- | --- | --- |',
    ...group.rows.map(row => `| ${escape(row.name)} | ${cell(row.lucity)} | ${cell(row.other)} |`),
  ].join('\n'));

  return [
    `# Lucity and ${name}`,
    '',
    `Source: ${domain}/comparisons/${comparison.slug}`,
    `Last checked: ${formatComparisonDate(comparison.checked)}, against ${comparison.sources}.`,
    '',
    comparison.intro,
    '',
    '## In short',
    '',
    comparison.short.join('\n\n'),
    '',
    `### ${name} is the better fit if`,
    '',
    ...comparison.fitOther.map(item => `- ${item}`),
    '',
    '### Lucity is the better fit if',
    '',
    ...comparison.fitLucity.map(item => `- ${item}`),
    '',
    `## ${securityScans.title}`,
    '',
    securityScans.intro,
    '',
    '## Feature by feature',
    '',
    comparison.tableIntro,
    '',
    features.join('\n\n'),
    '',
    comparison.tableFoot,
    '',
    points(`Where ${name} is ahead`, comparison.aheadOther),
    '',
    points('Where Lucity is ahead', comparison.aheadLucity),
    '',
    points('Where they simply differ', comparison.differ),
    '',
    ...(comparison.europe ? [`## Does ${name} host in the EU?`, '', comparison.europe, ''] : []),
    `## Is Lucity cheaper than ${name}?`,
    '',
    comparison.priceIntro,
    '',
    `| Setup, per month | ${name} | Lucity |`,
    '| --- | --- | --- |',
    ...comparison.prices.map(price => `| ${escape(`${price.setup}: ${price.detail}`)} | ${escape(`${price.other} (${price.otherNote})`)} | ${escape(`${price.lucity} (${price.lucityNote})`)} |`),
    '',
    comparison.priceMethod,
    '',
    `## Moving from ${name}`,
    '',
    comparison.moveIntro,
    '',
    `| On ${name} | On Lucity |`,
    '| --- | --- |',
    ...comparison.map.map(([theirs, ours]) => `| ${escape(theirs ?? '')} | ${escape(ours ?? '')} |`),
    '',
    ...comparison.steps.map((step, index) => `${index + 1}. ${step}`),
  ].join('\n');
}

export default defineNitroPlugin((nitroApp) => {
  nitroApp.hooks.hook('llms:generate', (_event, options) => {
    const section = {
      title: 'Comparisons',
      description: 'Lucity next to other platforms, checked against each platform\'s own docs. Every comparison says where the other platform is ahead.',
      links: [
        {
          title: 'How Lucity compares',
          description: 'Lucity next to Railway, Heroku, Render, Fly.io, Vercel, Deploio and Coolify, with one summary per platform.',
          href: `${options.domain}/comparisons`,
        },
        ...comparisons.map(comparison => ({
          title: `Lucity and ${comparison.name}`,
          description: comparisonDescription(comparison),
          href: `${options.domain}/comparisons/${comparison.slug}`,
        })),
      ],
    };
    const blog = options.sections.findIndex(existing => existing.title === 'Blog');
    options.sections.splice(blog === -1 ? options.sections.length : blog, 0, section);
  });

  nitroApp.hooks.hook('llms:generate:full', (_event, options, contents) => {
    contents.push(...comparisons.map(comparison => markdown(comparison, options.domain)));
  });
});
