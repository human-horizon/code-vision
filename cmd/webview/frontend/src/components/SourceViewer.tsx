import { createResource, Show } from 'solid-js';
import { api } from '~/lib/api';

interface SourceViewerProps {
  path: string;
  symbolName?: string;
}

export function SourceViewer(props: SourceViewerProps) {
  const [symbolData, symbolOps] = createResource(
    () => props.symbolName ? `${props.path}::${props.symbolName}` : null,
    async (key) => {
      if (!key) return null;
      const idx = key.indexOf('::');
      const path = key.slice(0, idx);
      const name = key.slice(idx + 2);
      return api.symbol(path, name);
    },
  );

  const [fileSource, fileSourceOps] = createResource(
    () => props.path && !props.symbolName ? props.path : null,
    async (path) => {
      if (!path) return '';
      return api.source(path);
    },
  );

  // Symbol view: symbol is selected and loaded
  return (
    <div class="h-full overflow-auto bg-gruvbox-bg p-4 font-mono text-sm">
      <Show when={symbolData()}>
        {(s) => (
          <>
            <div class="mb-2 border-b border-gruvbox-bg3 pb-2 text-gruvbox-fg">
              <span class="rounded bg-gruvbox-bg1 px-1.5 py-0.5 text-xs font-medium text-gruvbox-orange">
                {s().Kind}
              </span>{' '}
              <span class="font-bold text-gruvbox-green">{s().Name}</span>
              <span class="ml-4 text-xs text-gruvbox-gray">
                lines {s().StartLine}-{s().EndLine}
              </span>
            </div>
            <div class="highlight" innerHTML={s().sourceHTML} />
          </>
        )}
      </Show>

      {/* Symbol is loading */}
      <Show when={props.symbolName && symbolOps.loading}>
        <div class="flex h-full items-center justify-center text-gruvbox-gray">
          Loading symbol…
        </div>
      </Show>

      {/* Symbol errored */}
      <Show when={props.symbolName && symbolOps.error}>
        <div class="flex h-full items-center justify-center text-gruvbox-red">
          Error loading symbol: {symbolOps.error?.message}
        </div>
      </Show>

      {/* File source view: file selected, no symbol */}
      <Show when={!props.symbolName && fileSource()}>
        {(src) => (
          <>
            <div class="mb-2 border-b border-gruvbox-bg3 pb-2 text-xs text-gruvbox-gray">
              {props.path}
            </div>
            <pre class="overflow-x-auto whitespace-pre-wrap break-all text-gruvbox-fg">
              <code>{src()}</code>
            </pre>
          </>
        )}
      </Show>

      {/* File source loading */}
      <Show when={props.path && !props.symbolName && fileSourceOps.loading}>
        <div class="flex h-full items-center justify-center text-gruvbox-gray">
          Loading…
        </div>
      </Show>

      {/* No file selected */}
      <Show when={!props.path}>
        <div class="flex h-full items-center justify-center text-gruvbox-gray">
          Select a file to explore
        </div>
      </Show>
    </div>
  );
}
