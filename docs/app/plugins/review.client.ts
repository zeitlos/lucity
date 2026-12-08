interface VueInstance {
  type?: { __file?: string };
  parent?: VueInstance | null;
}

function vueSource(folder: string) {
  return (element: Element) => {
    let node: (Element & { __vueParentComponent?: VueInstance }) | null = element;
    while (node && !node.__vueParentComponent) {
      node = node.parentElement;
    }
    let instance = node?.__vueParentComponent ?? null;
    while (instance) {
      const file = instance.type?.__file;
      if (file && !file.includes('/node_modules/')) {
        return file.startsWith(`${folder}/`) ? file.slice(folder.length + 1) : file;
      }
      instance = instance.parent ?? null;
    }
    return undefined;
  };
}

export default defineNuxtPlugin(async () => {
  if (!import.meta.dev) {
    return;
  }
  const folder = String(useRuntimeConfig().public.reviewFolder ?? '');
  const { mountReview } = await import('../../../tools/review/review.js');
  mountReview({ project: 'Lucity docs', folder, source: vueSource(folder) });
});
