import { For, type JSX } from 'solid-js';
import type { Export, ParsedSignature } from '~/types';
import { tv } from 'tailwind-variants';

interface OutlineProps {
  exports: Export[];
  onSelect: (name: string) => void;
}

const outline = tv({
  base: 'w-full rounded px-2 py-1 text-left text-xs text-gruvbox-fg hover:bg-gruvbox-bg1 transition-colors',
});

export function Outline(props: OutlineProps) {
  return (
    <div class="h-full overflow-auto p-2">
      <h3 class="mb-2 px-2 text-xs font-bold uppercase tracking-wider text-gruvbox-gray">
        Outline
      </h3>
      <ul class="space-y-0.5">
        <For each={props.exports}>
          {(exp) => (
            <li>
              <button
                onClick={() => props.onSelect(exp.Name)}
                class={outline()}
                title={exp.Signature}
              >
                <div class="flex items-start gap-1">
                  <span class="mt-0.5 shrink-0">{iconForKind(exp.Kind)}</span>
                  <div class="min-w-0 flex-1 overflow-hidden">
                    <span class="font-bold text-gruvbox-green">{exp.Name}</span>
                    <span class="text-gruvbox-gray"> · line {exp.Line}</span>
                    <div class="mt-0.5 overflow-hidden text-ellipsis whitespace-nowrap font-mono text-[10px] leading-tight opacity-80">
                      <SignatureDisplay sig={exp.ParsedSignature} raw={exp.Signature} />
                    </div>
                  </div>
                </div>
              </button>
            </li>
          )}
        </For>
      </ul>
    </div>
  );
}

function SignatureDisplay({ sig, raw }: { sig?: ParsedSignature | null; raw?: string }) {
  if (sig && (sig.Params?.length || sig.Returns?.length)) {
    const parts: JSX.Element[] = [];
    parts.push(<span class="text-gruvbox-purple">(</span>);
    sig.Params.forEach((p, i) => {
      if (i > 0) parts.push(<span class="text-gruvbox-purple">, </span>);
      if (p.Name) parts.push(<span class="text-gruvbox-aqua">{p.Name}</span>);
      if (p.Name && p.Type) parts.push(<span class="text-gruvbox-purple">: </span>);
      if (p.Type) parts.push(<span class="text-gruvbox-orange">{p.Type}</span>);
    });
    parts.push(<span class="text-gruvbox-purple">)</span>);
    if (sig.Returns?.length) {
      parts.push(<span class="text-gruvbox-purple"> → </span>);
      parts.push(<span class="text-gruvbox-orange">{sig.Returns.join(', ')}</span>);
    }
    return <span class="truncate">{parts}</span>;
  }
  if (raw) {
    return <span class="truncate text-gruvbox-gray">{raw}</span>;
  }
  return null;
}

function iconForKind(kind: string): string {
  switch (kind) {
    case 'function':
    case 'method':
      return '🔧';
    case 'class':
      return '🏛️';
    case 'struct':
      return '🧱';
    case 'interface':
      return '🔌';
    case 'type':
      return '🏗️';
    case 'const':
      return '🔒';
    case 'variable':
      return '📋';
    default:
      return '📄';
  }
}
