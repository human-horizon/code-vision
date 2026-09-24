import { For, type JSX } from 'solid-js'
import { tv } from 'tailwind-variants'
import { PanelTitle } from '~/ui/panel'
import type { Export, ParsedSignature } from '~/types'

interface OutlineProps {
    exports: Export[]
    onSelect: (name: string) => void
}

const outlineItem = tv({
    base: 'w-full rounded px-2 py-1 text-left text-xs text-fg transition-colors hover:bg-bg-muted',
})

export function Outline(props: OutlineProps) {
    return (
        <div class="h-full overflow-auto p-2">
            <PanelTitle>Outline</PanelTitle>
            <ul class="space-y-0.5">
                <For each={props.exports}>
                    {(exp) => (
                        <li>
                            <button onClick={() => props.onSelect(exp.Name)} class={outlineItem()} title={exp.Signature}>
                                <div class="flex items-start gap-1">
                                    <span class="mt-0.5 shrink-0">{iconForKind(exp.Kind)}</span>
                                    <div class="min-w-0 flex-1 overflow-hidden">
                                        <span class="font-bold text-green">{exp.Name}</span>
                                        <span class="text-fg-muted"> · line {exp.Line}</span>
                                        <div class="mt-0.5 overflow-hidden font-mono text-[10px] leading-tight text-ellipsis whitespace-nowrap opacity-80">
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
    )
}

function SignatureDisplay(signatureProps: { sig?: ParsedSignature | null; raw?: string }) {
    const sig = () => signatureProps.sig
    const raw = () => signatureProps.raw

    if (sig() && (sig()!.Params?.length || sig()!.Returns?.length)) {
        const parts: JSX.Element[] = []
        parts.push(<span class="text-purple">(</span>)
        sig()!.Params.forEach((p, i) => {
            if (i > 0) parts.push(<span class="text-purple">, </span>)
            if (p.Name) parts.push(<span class="text-aqua">{p.Name}</span>)
            if (p.Name && p.Type) parts.push(<span class="text-purple">: </span>)
            if (p.Type) parts.push(<span class="text-orange">{p.Type}</span>)
        })
        parts.push(<span class="text-purple">)</span>)
        if (sig()!.Returns?.length) {
            parts.push(<span class="text-purple"> → </span>)
            parts.push(<span class="text-orange">{sig()!.Returns.join(', ')}</span>)
        }
        return <span class="truncate">{parts}</span>
    }
    if (raw()) {
        return <span class="truncate text-fg-muted">{raw()}</span>
    }
    return null
}

export function iconForKind(kind: string): string {
    switch (kind) {
        case 'function':
        case 'method':
            return '🔧'
        case 'class':
            return '🏛️'
        case 'struct':
            return '🧱'
        case 'interface':
            return '🔌'
        case 'type':
            return '🏗️'
        case 'const':
            return '🔒'
        case 'variable':
            return '📋'
        default:
            return '📄'
    }
}
