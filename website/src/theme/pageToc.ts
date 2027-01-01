import {useSyncExternalStore} from 'react';
import type {TOCItem} from '@docusaurus/mdx-loader';

// The current doc's headings, shared between the doc page and the sidebar.
//
// They live in different subtrees: the doc's headings are only reachable
// through useDoc(), inside DocItem's DocProvider, while the sidebar is rendered
// by DocRoot beside it, outside that provider. A React context would have to
// wrap both, which means swizzling DocRoot as well; a module-level store needs
// neither.
//
// The doc page publishes from an effect, so this is client-only: the server
// snapshot is always null and the static HTML carries no nested headings.
// That keeps hydration consistent, and the headings appear a frame after load.

export type PageTOC = {permalink: string; toc: readonly TOCItem[]};

let current: PageTOC | null = null;
const listeners = new Set<() => void>();

export function publishPageTOC(next: PageTOC | null): void {
  current = next;
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function usePageTOC(): PageTOC | null {
  return useSyncExternalStore(subscribe, () => current, () => null);
}
