import { createResource, Show } from 'solid-js'
import { api } from '~/lib/api'
import { Badge } from '~/ui/badge'

interface SourceViewerProps {
    path: string
    symbolName?: string
}

export function SourceViewer(props: SourceViewerProps) {
    const [symbolData] = createResource(
        () => (props.symbolName ? `${props.path}::${props.symbolName}` : null),
        async (key) => {
            if (!key) return null
            const idx = key.indexOf('::')
            const path = key.slice(0, idx)
            const name = key.slice(idx + 2)
            return api.symbol(path, name)
        },
    )

    const [fileSource] = createResource(
        () => (props.path && !props.symbolName ? props.path : null),
        async (path) => {
            if (!path) return ''
            return api.source(path)
        },
    )

    return (
        <div class="h-full overflow-auto bg-bg p-4 font-mono text-sm">
            <Show when={symbolData()}>
                {(s) => (
                    <>
                        <div class="mb-2 border-b border-border-strong pb-2 text-fg">
                            <Badge tone="orange">{s().Kind}</Badge>{' '}
                            <span class="font-bold text-green">{s().Name}</span>
                            <span class="ml-4 text-xs text-fg-muted">
                                lines {s().StartLine}-{s().EndLine}
                            </span>
                        </div>
                        {/* eslint-disable-next-line solid/no-innerhtml -- pre-highlighted HTML from the Go backend (chroma) */}
                        <div class="highlight" innerHTML={s().sourceHTML} />
                    </>
                )}
            </Show>

            <Show when={props.symbolName && symbolData.loading}>
                <div class="flex h-full items-center justify-center text-fg-muted">Loading symbol…</div>
            </Show>

            <Show when={props.symbolName && symbolData.error}>
                <div class="flex h-full items-center justify-center text-red">
                    Error loading symbol: {String(symbolData.error)}
                </div>
            </Show>

            <Show when={!props.symbolName && fileSource()}>
                {(src) => (
                    <>
                        <div class="mb-2 border-b border-border-strong pb-2 text-xs text-fg-muted">{props.path}</div>
                        <pre class="overflow-x-auto whitespace-pre-wrap break-all text-fg">
                            <code>{src()}</code>
                        </pre>
                    </>
                )}
            </Show>

            <Show when={props.path && !props.symbolName && fileSource.loading}>
                <div class="flex h-full items-center justify-center text-fg-muted">Loading…</div>
            </Show>

            <Show when={!props.path}>
                <div class="flex h-full items-center justify-center text-fg-muted">Select a file to explore</div>
            </Show>
        </div>
    )
}
